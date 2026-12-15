package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func onVercel(t *testing.T) *laraveltest.Client {
	t.Setenv("VERCEL", "1")
	t.Setenv("VERCEL_URL", "inventory-abc123.vercel.app")

	return tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
		"APP_URL":   "https://inventory.example.com",
	})).WithoutRedirects()
}

func TestVercelDeploymentHostsAreTrusted(t *testing.T) {
	client := onVercel(t)

	client.Get("http://inventory.example.com/login").AssertOK()
	client.Get("http://inventory-abc123.vercel.app/login").AssertOK()
	client.Get("http://evil.example.org/login").AssertBadRequest()
}

func TestVercelProxyHeadersMakeLinksHTTPS(t *testing.T) {
	client := onVercel(t)

	client.WithHeader("X-Forwarded-Proto", "https").
		Get("http://inventory-abc123.vercel.app/").
		AssertRedirectContains("https://inventory-abc123.vercel.app/dashboard")
}

func TestOtherHostsAreRefusedOffVercel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "https://inventory.example.com",
	}))

	client.Get("http://inventory-abc123.vercel.app/login").AssertBadRequest()
}
