package api

import "github.com/labstack/echo-contrib/echoprometheus"

func (r *Router) httpRoutes() {

	r.echo.GET("health", r.handler.Health)
	r.echo.GET("metrics", echoprometheus.NewHandler())

	v1 := r.echo.Group("/v1")
	_ = v1
}
