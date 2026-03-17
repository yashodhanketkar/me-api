package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/service"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Namable interface {
	GetName() string
}

type Controller[T Namable] struct {
	Svc        *service.Service[T]
	Name       string
	JWTHandler *config.JWTHandler
}

func New[T Namable](svc *service.Service[T], name string, jwt *config.JWTHandler) *Controller[T] {
	return &Controller[T]{Svc: svc, Name: name, JWTHandler: jwt}
}

func (c *Controller[T]) Create(w http.ResponseWriter, r *http.Request) {
	var object T
	err := json.NewDecoder(r.Body).Decode(&object)
	if err != nil {
		http.Error(w, "Failed to decode "+c.Name, http.StatusBadRequest)
		return
	}

	exists, err := c.Svc.GetByField("name", object.GetName())
	if err == nil || exists != nil {
		http.Error(w, c.Name+" already exists", http.StatusBadRequest)
		return
	}

	id, err := c.Svc.Create(object)
	if err != nil {
		http.Error(w, "Failed to create "+c.Name, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": fmt.Sprintf("%s created successfully", c.Name),
	})
}

func (c *Controller[T]) List(w http.ResponseWriter, r *http.Request) {
	objects, err := c.Svc.List()
	if err != nil {
		http.Error(w, "Failed to fetch "+c.Name, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(objects)
}

func (c *Controller[T]) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	object, err := c.Svc.Get(id)
	if err != nil {
		http.Error(w, "Failed to fetch "+c.Name, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(object)
}

func (c *Controller[T]) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	var update bson.M
	err := json.NewDecoder(r.Body).Decode(&update)

	if err != nil {
		http.Error(w, "Failed to decode "+c.Name, http.StatusBadRequest)
		return
	}

	object, err := c.Svc.Update(id, update)
	if err != nil {
		http.Error(w, "Failed to update "+c.Name, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		c.Name:    object,
		"message": c.Name + " updated successfully",
	})
}

func (c *Controller[T]) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	success, err := c.Svc.Delete(id)
	if err != nil || !success {
		http.Error(w, "Failed to delete "+c.Name, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": c.Name + " deleted successfully",
	})
}
