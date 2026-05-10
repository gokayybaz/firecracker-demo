package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"firecracker-demo/internal/repository"
	"firecracker-demo/internal/service"
)

type Handler struct {
	logger    *slog.Logger
	vmService *service.VMService
}

func NewHandler(logger *slog.Logger, vmService *service.VMService) *Handler {
	return &Handler{
		logger:    logger,
		vmService: vmService,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/vms", h.vms)
	mux.HandleFunc("/vms/", h.vmByID)
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) vms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listVMs(w, r)
	case http.MethodPost:
		h.createVM(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) vmByID(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/vms/")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "missing vm id", http.StatusBadRequest)
		return
	}

	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}

	switch {
	case r.Method == http.MethodGet && action == "":
		h.getVM(w, r, id)
	case r.Method == http.MethodDelete && action == "":
		h.deleteVM(w, r, id)
	case r.Method == http.MethodPost && action == "start":
		h.startVM(w, r, id)
	case r.Method == http.MethodPost && action == "stop":
		h.stopVM(w, r, id)
	default:
		http.Error(w, "route not found", http.StatusNotFound)
	}
}

func (h *Handler) createVM(w http.ResponseWriter, r *http.Request) {
	var req service.CreateVMRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	vm, err := h.vmService.Create(r.Context(), req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidRequest) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusCreated, vm)
}

func (h *Handler) listVMs(w http.ResponseWriter, r *http.Request) {
	vms, err := h.vmService.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, vms)
}

func (h *Handler) getVM(w http.ResponseWriter, r *http.Request, id string) {
	vm, err := h.vmService.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, vm)
}

func (h *Handler) startVM(w http.ResponseWriter, r *http.Request, id string) {
	vm, err := h.vmService.Start(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, vm)
}

func (h *Handler) stopVM(w http.ResponseWriter, r *http.Request, id string) {
	vm, err := h.vmService.Stop(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, vm)
}

func (h *Handler) deleteVM(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.vmService.Delete(r.Context(), id); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, repository.ErrNotFound) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
