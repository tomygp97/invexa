package product

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	appProduct "github.com/tomygp97/invexa/internal/application/product"
	product "github.com/tomygp97/invexa/internal/domain/product"
	"github.com/tomygp97/invexa/internal/infrastructure/http/dto"
	"github.com/tomygp97/invexa/internal/infrastructure/http/respond"
)

type Handler struct {
	svc *appProduct.Service
}

func NewHandler(svc *appProduct.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.svc.GetProducts(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, products)
}

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	product, err := h.svc.GetProductByID(r.Context(), id)
	if errors.Is(err, appProduct.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, appProduct.ErrNotFound.Error())
		return
	}
	if err != nil {
		slog.Error("get product by id", "id", id, "err", err)
		respond.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if err := respond.JSON(w, http.StatusOK, product); err != nil {
		slog.Error("encode get product by id response", "id", id, "err", err)
	}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p product.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.CreateProduct(r.Context(), &p); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, p)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p product.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p.ID = id

	if err := h.svc.UpdateProduct(r.Context(), &p); err != nil {
		switch {
		case errors.Is(err, appProduct.ErrNotFound):
			respond.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, appProduct.ErrInvalidPrice) || errors.Is(err, appProduct.ErrNameRequired) || errors.Is(err, appProduct.ErrDescriptionRequired):
			respond.Error(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("update product", "id", id, "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, p); err != nil {
		slog.Error("encode update product response", "id", id, "err", err)
	}
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	deleted, err := h.svc.DeleteProduct(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, appProduct.ErrNotFound):
			respond.Error(w, http.StatusNotFound, err.Error())
		default:
			slog.Error("delete product", "id", id, "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, dto.ProductDeletedResponse{
		ID:      id,
		Deleted: deleted,
	}); err != nil {
		slog.Error("encode delete product response", "id", id, "err", err)
	}
}
