package database_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestDriversAndModesParse(t *testing.T) {
	for in, want := range map[string]database.Driver{"postgres": database.Postgres, "PostgreSQL": database.Postgres, "sqlite": database.SQLite, "mariadb": database.MariaDB} {
		if got, err := database.ParseDriver(in); err != nil || got != want {
			t.Errorf("ParseDriver(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := database.ParseDriver("oracle"); err == nil {
		t.Error("ParseDriver accepted oracle")
	}
	if got := database.DriverOf("postgresql://localhost/app"); got != database.Postgres {
		t.Errorf("DriverOf = %q", got)
	}
	if mode, err := database.ParsePostgresMode(""); err != nil || mode != database.PostgresDatabase {
		t.Errorf("the default mode is %q, %v", mode, err)
	}
	if _, err := database.ParsePostgresMode("cluster"); err == nil {
		t.Error("ParsePostgresMode accepted cluster")
	}
}

func TestCheckNameRefusesUnsafeNames(t *testing.T) {
	for _, name := range []string{"tenantacme", "tenant_acme.sqlite", "acme-1"} {
		if err := database.CheckName(name); err != nil {
			t.Errorf("CheckName(%q) = %v", name, err)
		}
	}
	for _, name := range []string{"x; drop table tenants", "../../etc/passwd", "a..b", ""} {
		if err := database.CheckName(name); !errors.Is(err, database.ErrInvalidName) {
			t.Errorf("CheckName(%q) = %v", name, err)
		}
	}
}

// fakeManager is a database manager of a driver of its own.
type fakeManager struct{ database.SQLiteManager }

func TestTargetsNameDatabasesAndPickTheirManager(t *testing.T) {
	dir := t.TempDir()
	app := &config.Config{}
	app.Database.Connection = config.Connection{URL: "sqlite:" + filepath.Join(dir, "central.sqlite")}
	dbs := database.New(database.Options{Prefix: "tenant", Managers: database.DefaultManagers(database.PostgresDatabase).With(map[database.Driver]database.Manager{"fake": fakeManager{}}), App: app})
	ctx := context.Background()

	central, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer central.Close()
	acme := &tenant.Tenant{ID: "acme"}
	ctx = tenant.WithCurrent(ctx, nil, central)
	target, manager, err := dbs.Target(ctx, acme)
	if err != nil {
		t.Fatal(err)
	}
	if target.Name != "tenantacme.sqlite" || target.Driver != database.SQLite {
		t.Errorf("acme's database is %s on %s", target.Name, target.Driver)
	}
	if _, ok := manager.(database.SQLiteManager); !ok {
		t.Errorf("acme's manager is %T", manager)
	}

	custom := &tenant.Tenant{ID: "custom"}
	custom.Set(tenant.DataDBURL, "fake://elsewhere/db")
	if _, manager, err := dbs.Target(ctx, custom); err != nil {
		t.Fatal(err)
	} else if _, ok := manager.(fakeManager); !ok {
		t.Errorf("a fake:// tenant's manager is %T", manager)
	}

	bad := &tenant.Tenant{ID: "bad"}
	bad.Set(tenant.DataDBName, "x; drop")
	if _, _, err := dbs.Target(ctx, bad); !errors.Is(err, database.ErrInvalidName) {
		t.Errorf("an unsafe name gave %v", err)
	}
}

func TestConnectionsCloseTheLeastRecentlyUsedPool(t *testing.T) {
	conns := database.NewConnections(2)
	defer conns.Close()
	open := func() (*db.DB, error) { return db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver) }
	for _, id := range []string{"a", "b", "c"} {
		if _, err := conns.Get(id, id, open); err != nil {
			t.Fatal(err)
		}
	}
	if conns.Len() != 2 {
		t.Fatalf("%d pools are open", conns.Len())
	}
	conns.Forget("c")
	if conns.Len() != 1 {
		t.Fatalf("Forget left %d pools", conns.Len())
	}
}
