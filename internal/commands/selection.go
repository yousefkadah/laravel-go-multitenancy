package commands

import (
	"context"
	"flag"
	"strings"
	"sync"
	"sync/atomic"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// ids splits a comma separated list of tenant IDs, keeping their case.
func ids(value string) []string {
	var out []string
	for part := range strings.SplitSeq(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	return out
}

// selection holds the flags every per-tenant command shares: --tenants,
// --skip-failing, and --parallel.
type selection struct {
	tenants     string
	skipFailing bool
	parallel    int
}

func (s *selection) register(flags *flag.FlagSet) {
	flags.StringVar(&s.tenants, "tenants", "", "Run for the tenants with these comma separated `ids` (every tenant when omitted)")
	flags.BoolVar(&s.skipFailing, "skip-failing", false, "Go on with the other tenants when one fails")
	flags.IntVar(&s.parallel, "parallel", 1, "Run for this `count` of tenants at the same time")
}

// each runs fn for every selected tenant and prints each result. Without
// --skip-failing it starts no more tenants after one fails.
func (s *selection) each(ctx context.Context, t Tenancy, c *console.Console, fn func(ctx context.Context, tn *tenant.Tenant) (string, error)) error {
	selected, err := t.Select(ctx, ids(s.tenants))
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		c.Info("There are no tenants.")
		return nil
	}

	var (
		printing sync.Mutex
		failed   []string
		stopped  atomic.Bool
		running  sync.WaitGroup
	)
	slots := make(chan struct{}, max(s.parallel, 1))
	for i := range selected {
		tn := &selected[i]
		if stopped.Load() || ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		if stopped.Load() {
			<-slots
			break
		}
		running.Go(func() {
			defer func() { <-slots }()
			message, err := fn(t.End(ctx), tn)
			printing.Lock()
			defer printing.Unlock()
			if err != nil {
				failed = append(failed, tn.ID)
				c.Errorf("%s: %v", tn.ID, err)
				if !s.skipFailing {
					stopped.Store(true)
				}
				return
			}
			c.Successf("%s: %s", tn.ID, message)
		})
	}
	running.Wait()

	switch {
	case len(failed) == 0:
		return ctx.Err()
	case !s.skipFailing:
		c.Error("Stopped after a tenant failed. Pass --skip-failing to go on with the other tenants.")
	default:
		c.Errorf("%d of %d tenants failed: %s", len(failed), len(selected), strings.Join(failed, ", "))
	}

	return console.Exit(1)
}

// plural returns word, plural unless n is 1.
func plural(n int, word string) string {
	if n == 1 {
		return word
	}

	return word + "s"
}
