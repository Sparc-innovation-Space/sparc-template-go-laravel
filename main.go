// Laravel Go (beta) on SPARC Cloud: the framework's own entry point, with routes in routes/.
package main

import (
	laravel "go.laravel.com"

	"app/routes"
)

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/healthz",
		},
	})
}
