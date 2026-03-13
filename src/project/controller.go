package project

import (
	"encoding/json"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type controller struct {
	svc *service
}

func newController() *controller {
	return &controller{svc: newService()}
}

func (c *controller) list(w http.ResponseWriter, r *http.Request) {
	projects, err := c.svc.list()
	if err != nil {
		http.Error(w, "Failed to fetch projects", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(projects)
}

func (c *controller) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	project, err := c.svc.get(id)
	if err != nil {
		http.Error(w, "Failed to fetch project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(project)
}

func (c *controller) create(w http.ResponseWriter, r *http.Request) {
	var project Project
	err := json.NewDecoder(r.Body).Decode(&project)
	if err != nil {
		http.Error(w, "Failed to decode project", http.StatusBadRequest)
		return
	}

	exists, err := c.svc.repo.findByName(project.Name)
	if err == nil || exists != nil {
		http.Error(w, "Project already exists", http.StatusBadRequest)
		return
	}

	id, err := c.svc.create(project)
	if err != nil {
		http.Error(w, "Failed to create project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": "project created successfully",
	})
}

func (c *controller) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "`id` is required", http.StatusBadRequest)
		return
	}

	var update bson.M
	err := json.NewDecoder(r.Body).Decode(&update)

	if err != nil {
		http.Error(w, "Failed to decode project", http.StatusBadRequest)
		return
	}

	project, err := c.svc.update(id, update)
	if err != nil {
		http.Error(w, "Failed to update project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"project": project,
		"message": "project updated successfully",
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
		http.Error(w, "Failed to delete project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "project deleted successfully",
	})
}
