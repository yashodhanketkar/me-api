package users

import (
	"encoding/json"
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/utils"
)

type controller struct {
	svc *service
	jwt *config.JWTHandler
}

func newController(jwtHandler *config.JWTHandler) *controller {
	return &controller{svc: newService(), jwt: jwtHandler}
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

	exists, err := c.svc.repo.findByEmail(user.Email)
	if err == nil || !exists.ID.IsZero() {
		http.Error(w, "User already exists", http.StatusBadRequest)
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

func (c *controller) login(w http.ResponseWriter, r *http.Request) {
	var input User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Failed to decode user", http.StatusBadRequest)
		return
	}

	user, err := c.svc.repo.findByEmail(input.Email)
	if err != nil {
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	err = config.VerifyPassword(input.Password, user.Password)
	if err != nil {
		http.Error(w, "Failed to verify password: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":   c.jwt.Generate(&utils.JWTPayload{ID: user.ID.Hex()}),
		"message": "login successful",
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

func (c *controller) getSelf(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value("auth").(*utils.JWTPayload).ID
	if id == "" {
		http.Error(w, "Failed to read id", http.StatusBadRequest)
		return
	}

	user, err := c.svc.get(id)
	if err != nil {
		http.Error(w, "Failed to fetch user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
