package product

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}

func NewProduct(name, description string, price float64) (*Product, error) {
	switch {
	case name == "":
		return nil, ErrNameRequired
	case description == "":
		return nil, ErrDescriptionRequired
	case price < 0:
		return nil, ErrInvalidPrice
	}
	return &Product{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Price:       price,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		DeletedAt:   nil,
	}, nil
}

func (p *Product) Update(name, description string, price float64) error {
	switch {
	case name == "":
		return ErrNameRequired
	case description == "":
		return ErrDescriptionRequired
	case price < 0:
		return ErrInvalidPrice
	}
	p.Name = name
	p.Description = description
	p.Price = price
	p.UpdatedAt = time.Now().UTC()
	return nil
}
