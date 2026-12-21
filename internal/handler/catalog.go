package handler

import (
	"net/http"
)

type CatalogHandler struct {
	renderer Renderer
}

func NewCatalogHandler(renderer Renderer) *CatalogHandler {
	return &CatalogHandler{
		renderer: renderer,
	}
}

func (h *CatalogHandler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/catalog" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := h.renderer.Render(w, "catalog.html", nil)
	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}
}
