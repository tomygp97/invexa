package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	appProduct "github.com/tomygp97/invexa/internal/application/product"
	domainProduct "github.com/tomygp97/invexa/internal/domain/product"
)

type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetProducts(ctx context.Context) ([]domainProduct.Product, error) {
	q := `SELECT * FROM products WHERE deleted_at IS NULL ORDER BY created_at DESC`

	var products []domainProduct.Product
	err := r.db.SelectContext(ctx, &products, q)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (r *ProductRepository) GetProductByID(ctx context.Context, id string) (*domainProduct.Product, error) {
	q := `SELECT * FROM products WHERE id = ? AND deleted_at IS NULL`
	var product domainProduct.Product
	err := r.db.GetContext(ctx, &product, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, appProduct.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepository) CreateProduct(ctx context.Context, p *domainProduct.Product) error {
	q := `INSERT INTO products (id, name, description, price) VALUES (?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q, p.ID, p.Name, p.Description, p.Price)
	if err != nil {
		return err
	}

	return nil
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, p *domainProduct.Product) error {
	q := `UPDATE products SET name = ?, description = ?, price = ? WHERE id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, p.Name, p.Description, p.Price, p.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return appProduct.ErrNotFound
	}
	return nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, id string) (deleted bool, err error) {
	q := `UPDATE products SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	result, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if rowsAffected == 0 {
		return false, appProduct.ErrNotFound
	}
	return true, nil
}
