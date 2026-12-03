// Package events holds the events the tenancy package dispatches with
// Laravel's event dispatcher. Listen for them as for any event:
//
//	laravel.Listen(func(ctx context.Context, e events.TenantCreated) error {
//		return mail.Send(ctx, mails.Welcome{Tenant: e.Tenant})
//	})
//
// The root tenancy package re-exports each one (tenancy.TenantCreated is
// events.TenantCreated). A listener of an -ing event (such as
// TenantCreating) that returns an error stops what's about to happen. The
// event names are shared with the Laravel Rust package.
package events
