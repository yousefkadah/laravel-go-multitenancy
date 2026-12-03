package bootstrapper_test

import (
	"context"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/workflow"

	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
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
			a := testapp.New(t, testapp.Setup{
				Env:     map[string]string{"QUEUE_CONNECTION": connection},
				Options: func(options *laravel.Options) { options.Workflows = []any{NoteFlow{}} },
			})
			acme := a.Create("acme", "acme.test")
			globex := a.Create("globex", "globex.test")

			if _, err := workflow.Start(a.In(acme), NoteFlow{Body: "from a workflow"}); err != nil {
				t.Fatal(err)
			}
			if connection != "sync" {
				a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
			}
			if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"from a workflow"}) {
				t.Fatalf("acme's notes are %v", got)
			}
			if got := testapp.Notes(t, a.In(globex)); len(got) != 0 {
				t.Fatalf("globex's notes are %v", got)
			}
		})
	}
}
