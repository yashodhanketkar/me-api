package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"louapi/base/service"
	"louapi/config"
	"louapi/model"
	"louapi/utils"

	"go.mongodb.org/mongo-driver/v2/mongo"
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
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	exists, err := c.Svc.GetByField(ctx, "email", user.Email)
	if err == nil || err != mongo.ErrNoDocuments || exists != nil {
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "already exists")
		return
	}

	user.Password, err = config.HashPassword(user.Password)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "hash failed")
	}

	id, err := c.Svc.Create(ctx, user)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "create failed")
		return
	}

	w.Header().Set(utils.ContentType, utils.ContentTypeJSON)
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
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	user, err := c.Svc.GetByField(ctx, "email", input.Email)
	if err != nil || user == nil {
		fail(w, err, http.StatusUnauthorized, c.Name, r.Pattern, "invalid credentials")
		return
	}

	err = config.VerifyPassword(input.Password, user.Password)
	if err != nil {
		fail(w, err, http.StatusUnauthorized, c.Name, r.Pattern, "verify failed")
		return
	}

	token := c.Controller.JWTHandler.Generate(&utils.JWTPayload{ID: user.ID.Hex()})
	fmt.Printf("%+v\n", user.ID.Hex())

	w.Header().Set(utils.ContentType, utils.ContentTypeJSON)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":   token,
		"message": "login successful",
	})
}

func (c *UserController) Self(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	payload, ok := r.Context().Value(utils.AuthKey).(*utils.JWTPayload)
	if !ok {
		fail(w, errors.New("`id` required"), http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	id := payload.ID

	if id == "" {
		fail(w, errors.New("`id` required"), http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	user, err := c.Svc.Get(ctx, id)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "fetch failed")
		return
	}

	safeUser := user.ToDisplay()

	w.Header().Set(utils.ContentType, utils.ContentTypeJSON)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(safeUser)
}
