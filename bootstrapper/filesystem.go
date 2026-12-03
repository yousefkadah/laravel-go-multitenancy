package bootstrapper

import (
	"context"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// FilesystemBootstrapper turns on tenant disks for [Storage] and [Disk]:
// every path goes under the tenant's directory. Suffix is the directory
// pattern; %tenant% is replaced by the tenant's ID.
type FilesystemBootstrapper struct {
	Suffix string
}

// Kind is filesystem.
func (FilesystemBootstrapper) Kind() Kind { return Filesystem }

// Bootstrap stores the tenant's directory.
func (b FilesystemBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return WithValue(ctx, Filesystem, replaceTenant(b.Suffix, t.ID)), nil
}
