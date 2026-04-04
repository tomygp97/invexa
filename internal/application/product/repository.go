package product

import (
	"context"

	domainProduct "github.com/tomygp97/invexa/internal/domain/product"
)

type ProductRepository interface {
	GetProducts(ctx context.Context) ([]domainProduct.Product, error)
	GetProductByID(ctx context.Context, id string) (*domainProduct.Product, error)
	CreateProduct(ctx context.Context, p *domainProduct.Product) error
	UpdateProduct(ctx context.Context, p *domainProduct.Product) error
	DeleteProduct(ctx context.Context, id string) (deleted bool, err error)
}
