package product

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	domainProduct "github.com/tomygp97/invexa/internal/domain/product"
	"github.com/tomygp97/invexa/internal/infrastructure/http/respond"
)

type ProductService interface {
	GetProducts(ctx context.Context) ([]domainProduct.Product, error)
	GetProductByID(ctx context.Context, id string) (*domainProduct.Product, error)
	CreateProduct(ctx context.Context, name, description string, price float64) (*domainProduct.Product, error)
	UpdateProduct(ctx context.Context, id string, name, description string, price float64) (*domainProduct.Product, error)
	DeleteProduct(ctx context.Context, id string) (deleted bool, err error)
}

type Handler struct {
	svc ProductService
}

func NewHandler(svc ProductService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.svc.GetProducts(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		response = append(response, toProductResponse(p))
	}
	if err := respond.JSON(w, http.StatusOK, response); err != nil {
		slog.Error("encode get products response", "err", err)
	}
}

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	product, err := h.svc.GetProductByID(r.Context(), id)
	if errors.Is(err, domainProduct.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, domainProduct.ErrNotFound.Error())
		return
	}
	if err != nil {
		slog.Error("get product by id", "id", id, "err", err)
		respond.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if err := respond.JSON(w, http.StatusOK, toProductResponse(*product)); err != nil {
		slog.Error("encode get product by id response", "id", id, "err", err)
	}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	product, err := h.svc.CreateProduct(r.Context(), req.Name, req.Description, req.Price)
	if err != nil {
		switch {
		case errors.Is(err, domainProduct.ErrInvalidPrice),
			errors.Is(err, domainProduct.ErrNameRequired),
			errors.Is(err, domainProduct.ErrDescriptionRequired):
			respond.Error(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("create product", "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusCreated, toProductResponse(*product)); err != nil {
		slog.Error("encode create product response", "err", err)
	}
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	product, err := h.svc.UpdateProduct(r.Context(), id, req.Name, req.Description, req.Price)
	if err != nil {
		switch {
		case errors.Is(err, domainProduct.ErrInvalidPrice),
			errors.Is(err, domainProduct.ErrNameRequired),
			errors.Is(err, domainProduct.ErrDescriptionRequired):
			respond.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domainProduct.ErrNotFound):
			respond.Error(w, http.StatusNotFound, err.Error())
		default:
			slog.Error("update product", "id", id, "err", err)
			respond.Error(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, toProductResponse(*product)); err != nil {
		slog.Error("encode update product response", "id", id, "err", err)
	}
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	deleted, err := h.svc.DeleteProduct(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, domainProduct.ErrNotFound):
			respond.Error(w, http.StatusNotFound, err.Error())
		default:
			slog.Error("delete product", "id", id, "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, DeleteProductResponse{
		ID:      id,
		Deleted: deleted,
	}); err != nil {
		slog.Error("encode delete product response", "id", id, "err", err)
	}
}
