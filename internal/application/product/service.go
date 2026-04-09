package product

import (
	"context"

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
		return nil, domainProduct.ErrInvalidID
	}
	return s.productRepo.GetProductByID(ctx, id)
}

func (s *Service) CreateProduct(ctx context.Context, name, description string, price float64) (*domainProduct.Product, error) {
	p, err := domainProduct.NewProduct(name, description, price)
	if err != nil {
		return nil, err
	}

	return p, s.productRepo.CreateProduct(ctx, p)
}

func (s *Service) UpdateProduct(ctx context.Context, id string, name, description string, price float64) (*domainProduct.Product, error) {
	if id == "" {
		return nil, domainProduct.ErrInvalidID
	}

	p, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := p.Update(name, description, price); err != nil {
		return nil, err
	}

	return p, s.productRepo.UpdateProduct(ctx, p)
}

func (s *Service) DeleteProduct(ctx context.Context, id string) (deleted bool, err error) {
	if id == "" {
		return false, domainProduct.ErrInvalidID
	}
	return s.productRepo.DeleteProduct(ctx, id)
}
