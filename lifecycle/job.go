package lifecycle

import (
	"context"
	"fmt"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Job is one step of a lifecycle pipeline. It's the LifecycleJob of the
// Laravel Rust package:
//
//	type CreateCustomer struct{}
//
//	func (CreateCustomer) Step() lifecycle.Step { return "create_customer" }
//
//	func (CreateCustomer) Run(ctx context.Context, t *tenant.Tenant) error {
//		return billing.CreateCustomer(ctx, t.ID)
//	}
type Job interface {
	// Step names the job's step.
	Step() Step
	// Run runs the step for t. ctx runs centrally.
	Run(ctx context.Context, t *tenant.Tenant) error
}

// Registry maps steps to their jobs.
type Registry map[Step]Job

// Pipeline is jobs that run in order for a tenant.
type Pipeline []Job

// Run runs each job for t in order, stopping at the first error.
func (p Pipeline) Run(ctx context.Context, t *tenant.Tenant) error {
	for _, job := range p {
		if err := job.Run(ctx, t); err != nil {
			return fmt.Errorf("the %s step: %w", job.Step(), err)
		}
	}

	return nil
}

// Steps returns the steps of the pipeline's jobs.
func (p Pipeline) Steps() []Step {
	steps := make([]Step, len(p))
	for i, job := range p {
		steps[i] = job.Step()
	}

	return steps
}

// Build returns the pipeline of steps, with the job registered for each,
// followed by the extra jobs whose steps aren't built-in. An extra job of
// a built-in step replaces that step's job.
func (r Registry) Build(steps []Step, extra []Job) Pipeline {
	jobs := Registry{}
	for step, job := range r {
		jobs[step] = job
	}
	var custom Pipeline
	for _, job := range extra {
		if job.Step().Valid() {
			jobs[job.Step()] = job
		} else {
			custom = append(custom, job)
		}
	}
	var p Pipeline
	for _, step := range steps {
		if job, ok := jobs[step]; ok {
			p = append(p, job)
		}
	}

	return append(p, custom...)
}
