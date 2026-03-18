package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/model"
	"github.com/yashodhanketkar/meapi/src/service"
	"github.com/yashodhanketkar/meapi/src/utils"
)

type UserController struct {
	*Controller[model.User]
}

func NewUserController(
	userSvc *service.UserService,
	name string,
	jwt *config.JWTHandler,
) *UserController {
	return &UserController{
		Controller: New[model.User](userSvc.Service, name, jwt),
	}
}

func (c *UserController) Create(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Use /register instead", http.StatusMethodNotAllowed)
}

func (c *UserController) Register(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var user model.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Failed to decode user", http.StatusBadRequest)
		return
	}

	exists, err := c.Svc.GetByField(ctx, "email", user.Email)
	if err != nil || exists != nil {
		http.Error(w, "User already exists", http.StatusBadRequest)
		return
	}

	id, err := c.Svc.Create(ctx, user)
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

func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var input model.User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Failed to decode user", http.StatusBadRequest)
		return
	}

	user, err := c.Svc.GetByField(ctx, "email", input.Email)
	if err != nil {
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	err = config.VerifyPassword(input.Password, user.Password)
	if err != nil {
		http.Error(w, "Failed to verify password: "+err.Error(), http.StatusInternalServerError)
		return
	}

	token := c.Controller.JWTHandler.Generate(&utils.JWTPayload{ID: user.ID.Hex()})
	fmt.Printf("%+v\n", user.ID.Hex())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":   token,
		"message": "login successful",
	})
}

func (c *UserController) Self(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	fmt.Printf("%+v\n", r.Context().Value("auth"))

	id := r.Context().Value("auth").(*utils.JWTPayload).ID
	if id == "" {
		http.Error(w, "Failed to read id", http.StatusBadRequest)
		return
	}

	user, err := c.Svc.Get(ctx, id)
	if err != nil {
		http.Error(w, "Failed to fetch user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	safeUser := user.ToDisplay()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(safeUser)
}
