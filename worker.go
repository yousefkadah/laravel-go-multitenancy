package tenancy

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/console"
	"go.laravel.com/queue"
)

// queueWorkCommand is tenants:queue-work, a queue worker that runs every
// job in the tenant that dispatched it. Laravel's queue:work can't know
// about tenants, so jobs it runs start in the central application unless
// they embed TenantAware. tenants:queue-work restores the tenant before the
// job's payload is read, so every job, including Laravel's own queued mail,
// notifications, and listeners, and the models the job holds, comes from
// the tenant's database.
type queueWorkCommand struct {
	t *Tenancy

	queues        string
	concurrency   int
	sleep         int
	maxJobs       int
	maxTime       int
	stopWhenEmpty bool
}

func (*queueWorkCommand) Name() string { return "tenants:queue-work" }
func (*queueWorkCommand) Description() string {
	return "Process jobs on the queue, each in the tenant that dispatched it"
}

func (*queueWorkCommand) LongRunning() bool { return true }
func (*queueWorkCommand) WithTicks() bool   { return true }

func (*queueWorkCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "CONNECTION", Description: "The connection to work; omit it for the default connection"}}
}

func (w *queueWorkCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&w.queues, "queue", "", "The `queues` to work, in priority order, such as high,default")
	flags.IntVar(&w.concurrency, "concurrency", 1, "The `count` of jobs to run at the same time")
	flags.IntVar(&w.sleep, "sleep", 3, "How many `seconds` to wait before checking again when no job is available")
	flags.IntVar(&w.maxJobs, "max-jobs", 0, "Stop after taking this `count` of jobs, once they finish")
	flags.IntVar(&w.maxTime, "max-time", 0, "Stop after this many `seconds`, once running jobs finish")
	flags.BoolVar(&w.stopWhenEmpty, "stop-when-empty", false, "Stop once the queues are empty")
}

// restartKey is the cache key Laravel's queue:restart writes.
const restartKey = "laravel:queue-restart"

func (w *queueWorkCommand) Run(ctx context.Context, c *console.Console) error {
	if w.concurrency < 1 {
		return console.Usagef("--concurrency must be at least 1")
	}
	ctx = End(ctx)
	q := queue.From(ctx)
	connection := q.DefaultConnection()
	if len(c.Args) > 0 {
		connection = c.Args[0]
	}
	own, ok := q.QueueOf(connection)
	if !ok {
		return fmt.Errorf("queue connection `%s` isn't defined", connection)
	}
	if err := q.CheckConnection(connection); err != nil {
		return err
	}
	worker, err := q.Worker(connection)
	if err != nil {
		return err
	}
	queues := []string{own}
	if w.queues != "" {
		queues = ids(w.queues)
	}
	c.Infof("Processing jobs from %s:%s in their tenants. Press Ctrl+C to stop.", connection, strings.Join(queues, ","))

	var deadline time.Time
	if w.maxTime > 0 {
		deadline = time.Now().Add(time.Duration(w.maxTime) * time.Second)
	}
	startedWith, _, _ := cache.Get[string](ctx, restartKey)
	sleep := time.Duration(w.sleep) * time.Second
	slots := make(chan struct{}, w.concurrency)
	var running sync.WaitGroup
	var printing sync.Mutex
	taken := 0
	jobCtx := context.WithoutCancel(ctx)
	wait := func(d time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}

loop:
	for ctx.Err() == nil && (w.maxJobs == 0 || taken < w.maxJobs) && (deadline.IsZero() || time.Now().Before(deadline)) {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			continue
		}
		if restart, _, _ := cache.Get[string](ctx, restartKey); restart != startedWith {
			<-slots
			printing.Lock()
			c.Info("Restart signal received.")
			printing.Unlock()
			break
		}
		job, err := worker.Reserve(ctx, queues)
		switch {
		case ctx.Err() != nil:
			<-slots
		case err != nil:
			<-slots
			if w.stopWhenEmpty {
				running.Wait()
				return err
			}
			printing.Lock()
			c.Errorf("couldn't reserve a job, trying again in %s: %v", max(sleep, time.Second), err)
			printing.Unlock()
			wait(max(sleep, time.Second))
		case job == nil:
			<-slots
			if w.stopWhenEmpty {
				if len(slots) == 0 {
					break loop
				}
				// A running job may dispatch more, so look again once it's done.
				running.Wait()
				continue
			}
			wait(sleep)
		default:
			taken++
			running.Go(func() { w.process(jobCtx, worker, job, c, &printing, slots) })
		}
	}
	running.Wait()

	return nil
}

// process runs one job in its tenant.
func (w *queueWorkCommand) process(ctx context.Context, worker *queue.Worker, job queue.Reserved, c *console.Console, printing *sync.Mutex, slots chan struct{}) {
	defer func() { <-slots }()
	tctx, err := w.t.jobContext(ctx, job.Payload())
	if notFound, missing := errors.AsType[*NotFoundError](err); missing {
		_, _ = job.Delete(ctx)
		printing.Lock()
		c.Warnf("Deleted a job of tenant %s, which doesn't exist anymore.", notFound.Value)
		printing.Unlock()
		return
	}
	if err != nil {
		_, _ = job.Release(ctx, 10*time.Second)
		printing.Lock()
		c.Errorf("couldn't start a job's tenant, trying again in 10s: %v", err)
		printing.Unlock()
		return
	}
	processed, err := worker.Process(tctx, job)
	printing.Lock()
	defer printing.Unlock()
	if err != nil {
		c.Errorf("a job couldn't be settled: %v", err)
		return
	}
	if c.Verbosity == console.Quiet {
		return
	}
	line := strings.TrimPrefix(processed.Name, "app/")
	if id := ID(tctx); id != "" {
		line += " [" + id + "]"
	}
	if processed.Outcome != queue.Succeeded {
		line += " " + processed.Outcome.String()
	}
	line += fmt.Sprintf("  %s", processed.Duration.Round(time.Millisecond))
	if processed.Err != nil {
		line += "\n" + processed.Err.Error()
	}
	switch processed.Outcome {
	case queue.Succeeded:
		c.Success(line)
	case queue.Failed:
		c.Error(line)
	default:
		c.Warn(line)
	}
}

// jobContext returns ctx in the tenant whose ID a job's payload carries, or
// ctx itself for a central job.
func (t *Tenancy) jobContext(ctx context.Context, payload []byte) (context.Context, error) {
	id := TenantOfPayload(payload)
	if id == "" {
		return ctx, nil
	}
	tenant, err := t.Find(ctx, id)
	if err != nil {
		return ctx, err
	}

	return t.Initialize(ctx, tenant)
}

// TenantOfPayload returns the ID of the tenant that dispatched the queued
// job with payload, or "" for a job dispatched outside tenants. It's for
// custom workers.
func TenantOfPayload(payload []byte) string {
	var p struct {
		Hidden map[string]json.RawMessage `json:"hidden_context"`
	}
	if json.Unmarshal(payload, &p) != nil {
		return ""
	}
	var id string
	if json.Unmarshal(p.Hidden[hiddenTenantKey], &id) != nil {
		return ""
	}

	return cmp.Or(id, "")
}
