package handler

import (
	"html/template"
	"net/http"
)

type CatalogHandler struct {
	tmpl *template.Template
}

func NewCatalogHandler() *CatalogHandler {
	tmpl := template.Must(
		template.ParseFiles("templates/catalog.html"),
	)

	return &CatalogHandler{
		tmpl: tmpl,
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

	err := h.tmpl.Execute(w, nil)
	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}
}
