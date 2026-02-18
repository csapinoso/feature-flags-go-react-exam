package http

import (
	"encoding/json"
	"errors"
	"feature-flags-backend/core/application"
	"feature-flags-backend/core/domain"
	"net/http"
)

type flagDTO struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

func toDTO(f domain.Flag) flagDTO {
	return flagDTO{Key: f.Key(), Enabled: f.IsEnabled()}
}

func toDTOs(flags []domain.Flag) []flagDTO {
	out := make([]flagDTO, len(flags))
	for i, f := range flags {
		out[i] = toDTO(f)
	}
	return out
}

type FlagHandler struct {
	service *application.FlagService
}

func NewFlagHandler(service *application.FlagService) *FlagHandler {
	return &FlagHandler{service: service}
}

func (h *FlagHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.Health)
	mux.HandleFunc("GET /api/flags", h.ListFlags)
	mux.HandleFunc("GET /api/flags/{key}", h.GetFlag)
	mux.HandleFunc("POST /api/flags", h.CreateFlag)
	mux.HandleFunc("PATCH /api/flags/{key}", h.ToggleFlag)
}

func (h *FlagHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *FlagHandler) ListFlags(w http.ResponseWriter, _ *http.Request) {
	flags, err := h.service.ListFlags()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list flags")
		return
	}
	writeJSON(w, http.StatusOK, toDTOs(flags))
}

func (h *FlagHandler) GetFlag(w http.ResponseWriter, r *http.Request) {
	flag, err := h.service.GetFlag(r.PathValue("key"))
	if err != nil {
		if errors.Is(err, domain.ErrFlagNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get flag")
		return
	}
	writeJSON(w, http.StatusOK, toDTO(flag))
}

func (h *FlagHandler) CreateFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key     string `json:"key"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	flag, err := h.service.CreateFlag(body.Key, body.Enabled)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmptyKey), errors.Is(err, domain.ErrInvalidKeyFormat):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrFlagAlreadyExists):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "failed to create flag")
		}
		return
	}
	writeJSON(w, http.StatusCreated, toDTO(flag))
}

func (h *FlagHandler) ToggleFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	flag, err := h.service.ToggleFlag(r.PathValue("key"), body.Enabled)
	if err != nil {
		if errors.Is(err, domain.ErrFlagNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to toggle flag")
		return
	}
	writeJSON(w, http.StatusOK, toDTO(flag))
}
