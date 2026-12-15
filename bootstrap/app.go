package bootstrap

import (
	"net/url"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if os.Getenv("VERCEL") == "1" {
				trustVercel(m, cfg)
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	return inertia.Props{
		"name":                     config.From(r).App.Name,
		"status":                   r.Session().Get("status"),
		"auth.user":                user,
		"auth.can.manageInventory": user != nil && user.CanManageInventory(),
		"auth.can.manageUsers":     user != nil && user.IsAdmin(),
	}, nil
}

// trustVercel accepts Vercel's proxy headers, and the deployment and branch
// hosts Vercel assigns besides APP_URL, so preview deployments aren't refused.
func trustVercel(m *laravel.Middleware, cfg *config.Config) {
	m.Proxies = []string{"*"}

	hosts := []string{"*." + appHost(cfg.App.URL), appHost(cfg.App.URL)}
	for _, name := range []string{"VERCEL_URL", "VERCEL_BRANCH_URL", "VERCEL_PROJECT_PRODUCTION_URL"} {
		if host := os.Getenv(name); host != "" {
			hosts = append(hosts, host)
		}
	}

	m.Replace(middleware.TrustHosts{Hosts: hosts})
}

func appHost(appURL string) string {
	parsed, err := url.Parse(appURL)
	if err != nil {
		return ""
	}

	return parsed.Hostname()
}
