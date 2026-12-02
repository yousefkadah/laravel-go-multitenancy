package main

import (
	"net/url"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"
)

func TestSignUpCreatesAWorkspaceWithItsOwnNotes(t *testing.T) {
	client := laraveltest.New(t, Options(), laraveltest.Env(map[string]string{
		"DATABASE_URL":            "sqlite:" + filepath.Join(t.TempDir(), "central.sqlite"),
		"TENANCY_CENTRAL_DOMAINS": "localhost",
		"APP_URL":                 "http://localhost",
	}))
	client.Command("migrate --force").AssertSuccessful()

	client.WithoutRedirects().Post("http://localhost/signup", url.Values{"company": {"acme"}}).
		AssertRedirect("http://acme.localhost/")
	client.Post("http://localhost/signup", url.Values{"company": {"globex"}})

	client.Post("http://acme.localhost/notes", url.Values{"body": {"ship it"}}).AssertOK()
	client.Get("http://acme.localhost/").AssertOK().AssertSee("ship it")
	client.Get("http://globex.localhost/").AssertOK().AssertDontSee("ship it")
	client.Get("http://localhost/").AssertOK().AssertSee("Create my workspace")
}
