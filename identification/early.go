package identification

import "go.laravel.com/web"

// Early identifies the tenant in the global middleware stack, before
// sessions start, so the session, the CSRF token, and every route run in
// the tenant. The tenancy package adds it with
// tenancy.Config.EarlyIdentification. Central domains run centrally;
// unknown hosts get the NotFound response.
type Early struct{}

// Handle identifies the tenant by the configured strategy, except on
// central domains.
func (Early) Handle(r *web.Request, next web.Next) *web.Response {
	s := From(r)
	if s.IsCentral(r.Hostname()) {
		return next(r)
	}

	return s.Handle(r, next, s.Strategy)
}
