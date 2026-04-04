package product

import (
	"context"
	"time"

	"github.com/google/uuid"
	domainProduct "github.com/tomygp97/invexa/internal/domain/product"
)

type Service struct {
	productRepo ProductRepository
}

func NewService(productRepo ProductRepository) *Service {
	return &Service{productRepo: productRepo}
}

func (s *Service) GetProducts(ctx context.Context) ([]domainProduct.Product, error) {
	return s.productRepo.GetProducts(ctx)
}

func (s *Service) GetProductByID(ctx context.Context, id string) (*domainProduct.Product, error) {
	if id == "" {
		return nil, ErrInvalidID
	}
	return s.productRepo.GetProductByID(ctx, id)
}

func (s *Service) CreateProduct(ctx context.Context, p *domainProduct.Product) error {
	if p.Price < 0 {
		return ErrInvalidPrice
	}
	if p.Name == "" {
		return ErrNameRequired
	}
	if p.Description == "" {
		return ErrDescriptionRequired
	}
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now().UTC()
	return s.productRepo.CreateProduct(ctx, p)
}

func (s *Service) UpdateProduct(ctx context.Context, p *domainProduct.Product) error {
	if p.Price < 0 {
		return ErrInvalidPrice
	}
	if p.Name == "" {
		return ErrNameRequired
	}
	if p.Description == "" {
		return ErrDescriptionRequired
	}
	return s.productRepo.UpdateProduct(ctx, p)
}

func (s *Service) DeleteProduct(ctx context.Context, id string) (deleted bool, err error) {
	return s.productRepo.DeleteProduct(ctx, id)
}
