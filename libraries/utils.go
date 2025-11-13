package libraries

import (
	"net/http"
)

func ServeRoute(route string, mux *http.ServeMux, handler http.HandlerFunc, middleware ...func(http.Handler) http.Handler) error {
	// Apply middleware chain to the handler
	var finalHandler http.Handler = handler

	// Apply middleware in reverse order (so they execute in the order provided)
	for i := len(middleware) - 1; i >= 0; i-- {
		finalHandler = middleware[i](finalHandler)
	}

	// Register the route with the mux
	mux.Handle(route, finalHandler)

	return nil
}
