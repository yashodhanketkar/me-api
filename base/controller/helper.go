package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"louapi/utils"
)

func toDisplay[T any](objects []T) any {
	if len(objects) == 0 {
		return objects
	}

	if _, ok := any(*new(T)).(utils.Displayable); !ok {
		return objects
	}

	displayList := make([]any, len(objects))
	for i, obj := range objects {
		displayList[i] = any(obj).(utils.Displayable).ToDisplay()
	}

	return displayList
}

func validate_update[T any](obj T) error {
	if v, ok := any(obj).(utils.Validatable); ok && !v.IsValid() {
		return errors.New("failed to validate")
	}

	return nil
}

func withTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

func decode[T any](r *http.Request, v *T) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func responder(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func fail(
	w http.ResponseWriter, err error, status int,
	name, pattern, message string,
) {

	// log message to console
	log.Printf(
		"\033[31m[ERROR] %s %s %v\033[0m\n",
		name, pattern, err.Error(),
	)

	// send error message to client
	http.Error(w, message, http.StatusInternalServerError)
}
