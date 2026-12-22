package handler

import (
	"database/sql"
	"errors"
	"kamaz-parts/internal/product"
	"net/http"
	"net/url"
	"strconv"
)

type ProductHandler struct {
	renderer   Renderer
	repository product.Repository
}

func NewProductHandler(renderer Renderer, repository product.Repository) *ProductHandler {
	return &ProductHandler{
		renderer:   renderer,
		repository: repository,
	}
}

func (h *ProductHandler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := r.PathValue("id")
	idInt, err := strconv.ParseInt(id, 10, 64)

	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	p, err := h.repository.GetByID(r.Context(), idInt)

	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	page := r.URL.Query().Get("page")

	if page == "" {
		page = "1"
	}
	query := r.URL.Query().Get("q")

	returnURL := "/catalog?page=" + page

	if query != "" {
		returnURL += "&q=" + url.QueryEscape(query)
	}

	err = h.renderer.Render(w, "product.html", map[string]any{
		"Product":   p,
		"ReturnURL": returnURL,
	})
	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}
}
