package product

import "errors"

var ErrNotFound = errors.New("product not found")
var ErrInvalidID = errors.New("id is required")
var ErrInvalidPrice = errors.New("price must be equal or greater than 0")
var ErrNameRequired = errors.New("name is required")
var ErrDescriptionRequired = errors.New("description is required")
