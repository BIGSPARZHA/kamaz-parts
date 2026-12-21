package view

import (
	"html/template"
	"kamaz-parts/internal/handler"
	"net/http"
)

type TemplateRenderer struct {
	templates *template.Template
}

func NewTemplateRenderer() (*TemplateRenderer, error) {
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return nil, err
	}
	return &TemplateRenderer{
		templates: tmpl,
	}, nil
}

func (r *TemplateRenderer) Render(
	w http.ResponseWriter,
	name string,
	data any,
) error {
	return r.templates.ExecuteTemplate(w, name, data)
}

var _ handler.Renderer = (*TemplateRenderer)(nil)
