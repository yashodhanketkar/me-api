package controller

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/service"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Namable interface {
	GetName() string
}

type Displayable interface {
	ToDisplay() any
}

type Validatable interface {
	IsValid() bool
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
	ctx, cancel := withTimeout(r)
	defer cancel()

	var object T

	if err := decode(r, &object); err != nil {
		http.Error(w, "invalid"+c.Name, http.StatusBadRequest)
		return
	}

	if v, ok := any(object).(Validatable); ok && !v.IsValid() {
		http.Error(w, "Incorrect "+c.Name, http.StatusBadRequest)
		return
	}

	if exists, _ := c.Svc.GetByField(ctx, "name", object.GetName()); exists != nil {
		http.Error(w, c.Name+" already exists", http.StatusBadRequest)
		return
	}

	id, err := c.Svc.Create(ctx, object)
	if err != nil {
		http.Error(w, "create failed "+c.Name, http.StatusInternalServerError)
		return
	}

	responder(
		w, http.StatusCreated,
		map[string]interface{}{"id": id, "message": c.Name + " created"},
	)
}

func (c *Controller[T]) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	objects, err := c.Svc.List(ctx)
	if err != nil {
		http.Error(w, "fetch failed", http.StatusInternalServerError)
		return
	}

	response := toDisplay(objects)
	responder(w, http.StatusOK, response)
}

func (c *Controller[T]) Get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` required", http.StatusBadRequest)
		return
	}

	object, err := c.Svc.Get(ctx, id)
	if err != nil {
		http.Error(w, "fetch failed", http.StatusInternalServerError)
		return
	}

	responder(w, http.StatusOK, object)
}

func (c *Controller[T]) Update(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` required", http.StatusBadRequest)
		return
	}

	bodyByes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}

	var validTmp T
	json.Unmarshal(bodyByes, &validTmp)

	if err := validate_update[T](validTmp); err != nil {
		http.Error(w, "invalid "+err.Error(), http.StatusBadRequest)
		return
	}

	var update bson.M
	json.Unmarshal(bodyByes, &update)

	object, err := c.Svc.Update(ctx, id, update)
	if err != nil {
		http.Error(w, "update failed", http.StatusInternalServerError)
		return
	}

	responder(
		w, http.StatusOK,
		map[string]interface{}{c.Name: object, "message": c.Name + " updated"})
}

func (c *Controller[T]) Delete(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` required", http.StatusBadRequest)
		return
	}

	success, err := c.Svc.Delete(ctx, id)
	if err != nil || !success {
		http.Error(w, "Failed to delete "+c.Name, http.StatusInternalServerError)
		return
	}

	responder(w, http.StatusOK, map[string]interface{}{"message": c.Name + " deleted"})
}
