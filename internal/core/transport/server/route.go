package server

import (
	"net/http"

	"github.com/soylok/filmshelf/internal/core/transport/middleware"
)

type Route struct {
	Method      string
	Endpoint    string
	Handler     http.HandlerFunc
	Middlewares []middleware.Middleware
}
