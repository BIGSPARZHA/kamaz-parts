package handler

import (
	"net/http"
)

type ContactsHandler struct {
	renderer Renderer
}

func NewContactsHandler(renderer Renderer) *ContactsHandler {
	return &ContactsHandler{
		renderer: renderer,
	}
}

func (h *ContactsHandler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/contacts" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := h.renderer.Render(w, "contacts.html", nil)
	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}
}
