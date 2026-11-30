package server

import (
	"fmt"
	"net/http"

	"github.com/soylok/filmshelf/internal/core/transport/middleware"
)

type Version string

var (
	Version1 = Version("v1")
)

type Router struct {
	mux *http.ServeMux
	v   Version
}

func NewRouter(v Version) *Router {
	return &Router{
		mux: http.NewServeMux(),
		v:   v,
	}
}

func (r *Router) RegisterRoutes(routes []Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Endpoint)
		handler := middleware.Chain(route.Handler, route.Middlewares)
		r.mux.Handle(pattern, handler)
	}
}
