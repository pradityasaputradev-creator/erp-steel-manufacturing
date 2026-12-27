package inventory

import (
    "net/http"

    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

func (h *Handler) Register(mux *http.ServeMux) {
    mux.HandleFunc("GET /api/materials", h.list)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
    items, err := h.service.List()
    if err != nil {
        httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data"})
        return
    }
    httpx.JSON(w, http.StatusOK, items)
}
