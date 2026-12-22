package handler

import (
	"kamaz-parts/internal/product"
	"net/http"
	"strconv"
)

type CatalogHandler struct {
	renderer   Renderer
	repository product.Repository
}

func NewCatalogHandler(renderer Renderer, repository product.Repository) *CatalogHandler {
	return &CatalogHandler{
		renderer:   renderer,
		repository: repository,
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

	const pageSize = 20
	page := 1
	query := r.URL.Query().Get("q")
	pageNumStr := r.URL.Query().Get("page")

	var totalProducts int
	var totalPages int

	if query != "" {
		count, err := h.repository.CountSearch(r.Context(), query)
		if err != nil {
			http.Error(
				w,
				"Internal Server Error",
				http.StatusInternalServerError,
			)
			return
		}
		totalProducts = count
	} else {
		count, err := h.repository.Count(r.Context())
		if err != nil {
			http.Error(
				w,
				"Internal Server Error",
				http.StatusInternalServerError,
			)
			return
		}
		totalProducts = count
	}
	totalPages = (totalProducts + pageSize - 1) / pageSize

	if pageNumStr != "" {
		pageNum, err := strconv.Atoi(pageNumStr)
		if err == nil && pageNum > 0 {
			page = pageNum
		}
	}

	if totalPages > 0 && page > totalPages {
		page = totalPages
	}

	offset := (page - 1) * pageSize

	var products []product.Product
	var err error

	if query != "" {
		products, err = h.repository.Search(r.Context(), query, pageSize, offset)
	} else {
		products, err = h.repository.GetAll(r.Context(), pageSize, offset)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}

	err = h.renderer.Render(w, "catalog.html", map[string]any{
		"Products":     products,
		"Query":        query,
		"CurrentPage":  page,
		"TotalPages":   totalPages,
		"PreviousPage": page - 1,
		"NextPage":     page + 1,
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
