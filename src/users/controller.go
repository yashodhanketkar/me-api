package users

import (
	"encoding/json"
	"net/http"
)

type controller struct {
	svc *service
}

func newController(svc *service) *controller {
	return &controller{svc: svc}
}

func (c *controller) create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("created"))
}

func (c *controller) list(w http.ResponseWriter, r *http.Request) {
	users, err := c.svc.list()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (c *controller) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	user, err := c.svc.get(id)
	if err != nil {
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
