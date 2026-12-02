package tenancy

import (
	"context"
	"io"
	"iter"
	"path"
	"strings"
	"time"

	"go.laravel.com/storage"
)

// TenantDisk is a storage disk scoped to a tenant: every path is put under
// the tenant's directory (Config.FilesystemSuffix, tenant<id> by default)
// on the disk it wraps, and listed paths come back without it. Outside a
// tenant, or with the filesystem bootstrapper off, it's the disk itself.
//
// It has the methods of *storage.Disk that take a path, so swapping
// storage.From(r) for tenancy.Storage(r) is the only change:
//
//	err := tenancy.Storage(r).Put(r, "avatars/1.png", png)
type TenantDisk struct {
	disk   *storage.Disk
	prefix string
}

// Storage returns the default disk, scoped to ctx's tenant.
func Storage(ctx context.Context) *TenantDisk {
	return scopedDisk(ctx, storage.From(ctx))
}

// Disk returns the disk named name, scoped to ctx's tenant.
func Disk(ctx context.Context, name string) *TenantDisk {
	return scopedDisk(ctx, storage.From(ctx).Disk(name))
}

func scopedDisk(ctx context.Context, disk *storage.Disk) *TenantDisk {
	if !scopedBy(ctx, "filesystem") {
		return &TenantDisk{disk: disk}
	}

	return &TenantDisk{disk: disk, prefix: replaceTenant(From(ctx).Config().FilesystemSuffix, ID(ctx)) + "/"}
}

// Unscoped returns the disk this disk wraps.
func (d *TenantDisk) Unscoped() *storage.Disk { return d.disk }

// Prefix returns the directory the disk puts paths under, such as
// tenantacme/, or "" outside a tenant.
func (d *TenantDisk) Prefix() string { return d.prefix }

// Path returns the path on the wrapped disk of p.
func (d *TenantDisk) Path(p string) string {
	if d.prefix == "" {
		return p
	}

	return d.prefix + strings.TrimPrefix(path.Clean("/"+p), "/")
}

func (d *TenantDisk) strip(p string) string { return strings.TrimPrefix(p, d.prefix) }

func (d *TenantDisk) ReadStream(ctx context.Context, p string) (*storage.File, error) {
	return d.disk.ReadStream(ctx, d.Path(p))
}

func (d *TenantDisk) WriteStream(ctx context.Context, p string, r io.Reader) error {
	return d.disk.WriteStream(ctx, d.Path(p), r)
}

func (d *TenantDisk) Put(ctx context.Context, p string, contents []byte) error {
	return d.disk.Put(ctx, d.Path(p), contents)
}

func (d *TenantDisk) Get(ctx context.Context, p string) ([]byte, error) {
	return d.disk.Get(ctx, d.Path(p))
}

func (d *TenantDisk) GetWithLimit(ctx context.Context, p string, limit int64) ([]byte, error) {
	return d.disk.GetWithLimit(ctx, d.Path(p), limit)
}

func (d *TenantDisk) Metadata(ctx context.Context, p string) (storage.Metadata, error) {
	return d.disk.Metadata(ctx, d.Path(p))
}

func (d *TenantDisk) Exists(ctx context.Context, p string) (bool, error) {
	return d.disk.Exists(ctx, d.Path(p))
}

func (d *TenantDisk) Missing(ctx context.Context, p string) (bool, error) {
	return d.disk.Missing(ctx, d.Path(p))
}

func (d *TenantDisk) Size(ctx context.Context, p string) (int64, error) {
	return d.disk.Size(ctx, d.Path(p))
}

func (d *TenantDisk) LastModified(ctx context.Context, p string) (time.Time, error) {
	return d.disk.LastModified(ctx, d.Path(p))
}

func (d *TenantDisk) MimeType(ctx context.Context, p string) (string, error) {
	return d.disk.MimeType(ctx, d.Path(p))
}

func (d *TenantDisk) Delete(ctx context.Context, p string) error {
	return d.disk.Delete(ctx, d.Path(p))
}

func (d *TenantDisk) Copy(ctx context.Context, p, destination string) error {
	return d.disk.Copy(ctx, d.Path(p), d.Path(destination))
}

func (d *TenantDisk) Move(ctx context.Context, p, destination string) error {
	return d.disk.Move(ctx, d.Path(p), d.Path(destination))
}

func (d *TenantDisk) list(seq iter.Seq2[string, error]) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for p, err := range seq {
			if !yield(d.strip(p), err) {
				return
			}
		}
	}
}

func (d *TenantDisk) Files(ctx context.Context, directory string) iter.Seq2[string, error] {
	return d.list(d.disk.Files(ctx, d.Path(directory)))
}

func (d *TenantDisk) AllFiles(ctx context.Context, directory string) iter.Seq2[string, error] {
	return d.list(d.disk.AllFiles(ctx, d.Path(directory)))
}

func (d *TenantDisk) Directories(ctx context.Context, directory string) iter.Seq2[string, error] {
	return d.list(d.disk.Directories(ctx, d.Path(directory)))
}

func (d *TenantDisk) AllDirectories(ctx context.Context, directory string) iter.Seq2[string, error] {
	return d.list(d.disk.AllDirectories(ctx, d.Path(directory)))
}

func (d *TenantDisk) MakeDirectory(ctx context.Context, p string) error {
	return d.disk.MakeDirectory(ctx, d.Path(p))
}

func (d *TenantDisk) DirectoryExists(ctx context.Context, p string) (bool, error) {
	return d.disk.DirectoryExists(ctx, d.Path(p))
}

func (d *TenantDisk) DeleteDirectory(ctx context.Context, p string) error {
	return d.disk.DeleteDirectory(ctx, d.Path(p))
}

func (d *TenantDisk) URL(ctx context.Context, p string) (string, error) {
	return d.disk.URL(ctx, d.Path(p))
}

func (d *TenantDisk) TemporaryURL(ctx context.Context, p string, lifetime time.Duration) (string, error) {
	return d.disk.TemporaryURL(ctx, d.Path(p), lifetime)
}

func (d *TenantDisk) TemporaryUploadURL(ctx context.Context, p string, lifetime time.Duration) (storage.SignedRequest, error) {
	return d.disk.TemporaryUploadURL(ctx, d.Path(p), lifetime)
}
