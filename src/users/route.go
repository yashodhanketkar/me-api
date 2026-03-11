package users

import "net/http"

func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	controller := newController(newService())

	mux.HandleFunc("POST /", controller.create)
	mux.HandleFunc("GET /", controller.list)
	mux.HandleFunc("GET /{id}", controller.get)

	return mux
}
