package tests

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"APP_URL":              "https://utas.test",
			"DATABASE_URL":         "sqlite:" + filepath.Join(os.TempDir(), "utas-test.sqlite"),
			"BCRYPT_ROUNDS":        "4",
			"CACHE_STORE":          "memory",
			"OTEL_SDK_DISABLED":    "true",
			"SESSION_DRIVER":       "memory",
			"THREADS_ACCESS_TOKEN": "",
			"OPENAI_API_KEY":       "",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.FakeDisk(),
	}, with...)
	return laraveltest.New(t, bootstrap.Options(), with...)
}
