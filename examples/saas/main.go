// Command saas is a small domain-based multi-tenant application: a central
// site where companies sign up, and a notes app each company reaches on its
// own subdomain. Its handlers never mention tenants: the package scopes the
// database, cache, and queued jobs for them.
package main

import (
	laravel "go.laravel.com"
)

func main() {
	laravel.Run(Options())
}
