package libraries

import (
	"net/http"
)

func ServeRoute(route string, mux *http.ServeMux, handler http.HandlerFunc, middleware ...func(http.Handler) http.Handler) error {
	var finalHandler http.Handler = handler

	for i := len(middleware) - 1; i >= 0; i-- {
		finalHandler = middleware[i](finalHandler)
	}

	mux.Handle(route, finalHandler)

	return nil
}
