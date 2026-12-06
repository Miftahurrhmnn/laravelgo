package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
	"app/handlers/posts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	
	route.Get("/posts", posts.Index)

	route.Get("/greeting", func(r *web.Request) *web.Response {
	   return web.Text("Hello World")
   })


	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})

}
