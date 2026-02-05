package research

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	svc *service
}

func NewHandler(svc *service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /research", h.GetResearch)
	mux.HandleFunc("POST /research", h.CreateResearch)
}

func (h *Handler) GetResearch(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.list(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) CreateResearch(w http.ResponseWriter, r *http.Request) {
	var research Research
	if err := json.NewDecoder(r.Body).Decode(&research); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.svc.create(r.Context(), research); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
