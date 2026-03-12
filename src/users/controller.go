package users

import (
	"encoding/json"
	"net/http"
)

type controller struct {
	svc *service
}

func newController() *controller {
	return &controller{svc: newService()}
}

func (c *controller) list(w http.ResponseWriter, r *http.Request) {
	users, err := c.svc.list()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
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

func (c *controller) create(w http.ResponseWriter, r *http.Request) {
	var user User
	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		http.Error(w, "Failed to decode user", http.StatusBadRequest)
		return
	}

	id, err := c.svc.create(user)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": "user created successfully",
	})
}

func (c *controller) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id != "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Failed to decode user", http.StatusBadRequest)
		return
	}

	userDisplay, err := c.svc.update(id, user)
	if err != nil {
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user":    userDisplay,
		"message": "user updated successfully",
	})
}

func (c *controller) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	err := c.svc.delete(id)
	if err != nil {
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "user deleted successfully",
	})
}
