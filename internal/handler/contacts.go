package handler

import (
	"html/template"
	"net/http"
)

type ContactsHandler struct {
	tmpl *template.Template
}

func NewContactsHandler() *ContactsHandler {
	tmpl := template.Must(
		template.ParseFiles("templates/contacts.html"),
	)

	return &ContactsHandler{
		tmpl: tmpl,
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
