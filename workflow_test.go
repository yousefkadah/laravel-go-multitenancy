package tenancy_test

import (
	"context"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

// NoteFlow is a workflow that knows nothing about tenants.
type NoteFlow struct {
	Body string
}

func (f NoteFlow) Handle(run *workflow.Run) error {
	return run.Do("write the note", func(ctx context.Context) error {
		return db.Table("notes").Insert(ctx, db.Values{"body": f.Body})
	})
}

func TestAWorkflowStartedInATenantRunsInThatTenant(t *testing.T) {
	for _, connection := range []string{"sync", "database"} {
		t.Run(connection, func(t *testing.T) {
			a := newApp(t, setup{
				env:     map[string]string{"QUEUE_CONNECTION": connection},
				options: func(options *laravel.Options) { options.Workflows = []any{NoteFlow{}} },
			})
			acme := a.create("acme", "acme.test")
			globex := a.create("globex", "globex.test")

			if _, err := workflow.Start(a.in(acme), NoteFlow{Body: "from a workflow"}); err != nil {
				t.Fatal(err)
			}
			if connection != "sync" {
				a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
			}
			if got := notes(t, a.in(acme)); !slices.Equal(got, []string{"from a workflow"}) {
				t.Fatalf("acme's notes are %v", got)
			}
			if got := notes(t, a.in(globex)); len(got) != 0 {
				t.Fatalf("globex's notes are %v", got)
			}
		})
	}
}
