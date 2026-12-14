package routes

import (

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Laravel Go on SPARC Cloud</title></head>
<body><h1>Hello from Laravel Go</h1><p>Edit routes/web.go, commit, and push to deploy.</p></body></html>`

// Web registers the web routes. Laravel Go is in beta: its APIs may change before 1.0.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.HTML(page)
	})
}
