package controller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"louapi/base/service"
	"louapi/config"
	"louapi/utils"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Controller[T utils.Namable] struct {
	Svc        *service.Service[T]
	Name       string
	JWTHandler *config.JWTHandler
}

func New[T utils.Namable](
	svc *service.Service[T],
	name string,
	jwt *config.JWTHandler,
) *Controller[T] {
	return &Controller[T]{Svc: svc, Name: name, JWTHandler: jwt}
}

func (c *Controller[T]) Create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	var object T

	if err := decode(r, &object); err != nil {
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	if v, ok := any(object).(utils.Validatable); ok && !v.IsValid() {
		err := errors.New("Field validation failed")
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	exists, err := c.Svc.GetByField(ctx, "name", object.GetName())
	if err != nil && err != mongo.ErrNoDocuments {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "unexepcted error")
		return
	} else if exists != nil {
		fail(w, errors.New("already exists"), http.StatusBadRequest, c.Name, r.Pattern, "already exists")
		return
	}

	id, err := c.Svc.Create(ctx, object)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "create failed")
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
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "fetch failed")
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
		err := errors.New("`id` required")
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "`id` required")
		return
	}

	object, err := c.Svc.Get(ctx, id)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "fetch failed")
		return
	}

	responder(w, http.StatusOK, object)
}

func (c *Controller[T]) Update(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	id := r.PathValue("id")
	if id == "" {
		err := errors.New("`id` required")
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "`id` required")
		return
	}

	bodyByes, err := io.ReadAll(r.Body)
	if err != nil {
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	var validTmp T
	json.Unmarshal(bodyByes, &validTmp)

	if err := validate_update[T](validTmp); err != nil {
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	var update bson.M
	if err := json.Unmarshal(bodyByes, &update); err != nil {
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "invalid")
		return
	}

	object, err := c.Svc.Update(ctx, id, update)
	if err != nil {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "update failed")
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
		err := errors.New("`id` required")
		fail(w, err, http.StatusBadRequest, c.Name, r.Pattern, "`id` required")
		return
	}

	success, err := c.Svc.Delete(ctx, id)
	if err != nil || !success {
		fail(w, err, http.StatusInternalServerError, c.Name, r.Pattern, "failed to delete")
		return
	}

	responder(w, http.StatusOK, map[string]interface{}{"message": c.Name + " deleted"})
}
