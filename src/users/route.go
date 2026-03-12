package users

import "net/http"

func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	controller := newController()

	mux.HandleFunc("POST /", controller.create)
	mux.HandleFunc("GET /", controller.list)
	mux.HandleFunc("GET /{id}", controller.get)
	mux.HandleFunc("PUT /{id}", controller.update)
	mux.HandleFunc("DELETE /{id}", controller.delete)

	return mux
}
