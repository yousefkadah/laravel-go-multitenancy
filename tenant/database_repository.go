package tenant

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
)

// DatabaseRepository is the default [Repository]: it reads and writes the
// central tenants and domains tables, on the central database even while
// ctx runs in a tenant.
type DatabaseRepository struct{}

var _ Repository = DatabaseRepository{}

func tenants() *db.Query { return db.Table(Tenant{}.TableName()) }

func domains() *db.Query { return db.Table(Domain{}.TableName()) }

// Find returns the tenant with id, with its domains.
func (r DatabaseRepository) Find(ctx context.Context, id string) (*Tenant, error) {
	ctx = Central(ctx)
	found, err := tenants().WhereEq("id", id).Get[Tenant](ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, &NotFoundError{By: "id", Value: id}
	}
	t := &found[0]
	t.Domains, err = r.Domains(ctx, t.ID)

	return t, err
}

// FindByDomain returns the tenant that owns domain.
func (r DatabaseRepository) FindByDomain(ctx context.Context, domain string) (*Tenant, error) {
	domain = strings.ToLower(domain)
	ctx = Central(ctx)
	ids, err := domains().WhereEq("domain", domain).Pluck[string](ctx, "tenant_id")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, &NotFoundError{By: "domain", Value: domain}
	}

	return r.Find(ctx, ids[0])
}

// Select returns the tenants with ids, or every tenant but pending ones.
func (DatabaseRepository) Select(ctx context.Context, ids []string) ([]Tenant, error) {
	query := tenants().OrderBy("id")
	if len(ids) > 0 {
		query = query.WhereIn("id", ids)
	} else {
		query = query.WhereJSONDoesntContainKey("data->" + DataPending)
	}
	found, err := query.Get[Tenant](Central(ctx))
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(found, func(t Tenant) bool { return t.ID == id }) {
			return nil, &NotFoundError{By: "id", Value: id}
		}
	}

	return found, nil
}

// Pending returns the pending tenants, oldest first.
func (DatabaseRepository) Pending(ctx context.Context) ([]Tenant, error) {
	return pending().Get[Tenant](Central(ctx))
}

func pending() *db.Query {
	return tenants().WhereJSONContainsKey("data->" + DataPending).OrderBy("created_at").OrderBy("id")
}

// Domains returns the domains of the tenant with id.
func (DatabaseRepository) Domains(ctx context.Context, id string) ([]Domain, error) {
	return domains().WhereEq("tenant_id", id).OrderBy("id").Get[Domain](Central(ctx))
}

// Insert saves a new tenant and its domains in one transaction.
func (DatabaseRepository) Insert(ctx context.Context, t *Tenant, names []string) error {
	return db.Transaction(Central(ctx), func(ctx context.Context) error {
		if err := tenants().Insert(ctx, db.Values{"id": t.ID, "data": t.Data, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt}); err != nil {
			return err
		}
		for _, name := range names {
			domain, err := insertDomain(ctx, t.ID, name, t.CreatedAt)
			if err != nil {
				return err
			}
			t.Domains = append(t.Domains, domain)
		}

		return nil
	})
}

func insertDomain(ctx context.Context, tenantID, name string, now time.Time) (Domain, error) {
	domain := Domain{Domain: name, TenantID: tenantID, CreatedAt: now, UpdatedAt: now}
	id, err := domains().InsertGetID(ctx, db.Values{"domain": name, "tenant_id": tenantID, "created_at": now, "updated_at": now})
	domain.ID = id

	return domain, err
}

// Update saves the tenant's data.
func (DatabaseRepository) Update(ctx context.Context, t *Tenant) error {
	t.UpdatedAt = time.Now().UTC()
	affected, err := tenants().WhereEq("id", t.ID).Update(Central(ctx), db.Values{"data": t.Data, "updated_at": t.UpdatedAt})
	if err != nil {
		return err
	}
	if affected == 0 {
		return &NotFoundError{By: "id", Value: t.ID}
	}

	return nil
}

// Delete deletes the tenant with id and its domains in one transaction.
func (DatabaseRepository) Delete(ctx context.Context, id string) error {
	return db.Transaction(Central(ctx), func(ctx context.Context) error {
		if _, err := domains().WhereEq("tenant_id", id).Delete(ctx); err != nil {
			return err
		}
		_, err := tenants().WhereEq("id", id).Delete(ctx)

		return err
	})
}

// AddDomain adds domain to the tenant with id.
func (DatabaseRepository) AddDomain(ctx context.Context, id, domain string) (Domain, error) {
	return insertDomain(Central(ctx), id, domain, time.Now().UTC())
}

// RemoveDomain removes domain.
func (DatabaseRepository) RemoveDomain(ctx context.Context, domain string) error {
	_, err := domains().WhereEq("domain", domain).Delete(Central(ctx))

	return err
}

// ClaimPending claims the oldest pending tenant, locking its row so two
// sign-ups never claim the same one.
func (DatabaseRepository) ClaimPending(ctx context.Context, data map[string]any, names []string) (*Tenant, error) {
	var claimed *Tenant
	err := db.Transaction(Central(ctx), func(ctx context.Context) error {
		candidates, err := pending().Limit(1).LockForUpdate().Get[Tenant](ctx)
		if err != nil || len(candidates) == 0 {
			return err
		}
		t := candidates[0]
		t.Forget(DataPending)
		for key, value := range data {
			t.Set(key, value)
		}
		if t.Data.V == nil {
			t.Data.V = map[string]any{}
		}
		now := time.Now().UTC()
		t.UpdatedAt = now
		updated, err := tenants().WhereEq("id", t.ID).WhereJSONContainsKey("data->"+DataPending).Update(ctx, db.Values{"data": t.Data, "updated_at": now})
		if err != nil || updated == 0 {
			return err
		}
		for _, name := range names {
			domain, err := insertDomain(ctx, t.ID, name, now)
			if err != nil {
				return err
			}
			t.Domains = append(t.Domains, domain)
		}
		claimed = &t

		return nil
	})

	return claimed, err
}
