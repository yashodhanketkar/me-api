package users

import "net/http"

func Routes(mux *http.ServeMux) *http.ServeMux {
	controller := newController(newService())
	mux.HandleFunc("POST /users", controller.create)
	mux.HandleFunc("GET /users", controller.list)
	mux.HandleFunc("GET /users/{id}", controller.get)
	return mux
}
