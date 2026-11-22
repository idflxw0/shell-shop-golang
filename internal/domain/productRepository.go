package domain

import "context"

// ProductRepository defines the storage operations for the catalog.
type ProductRepository interface {
	// Create stores a new product, generating its PDT- business ID, and returns it as stored.
	Create(ctx context.Context, p NewProduct) (Product, error)

	// FindByID returns a product by its internal id. It returns ErrNotFound if there is none.
	FindByID(ctx context.Context, id int64) (Product, error)

	// FindByBusinessID returns a product by its PDT- id. It returns ErrNotFound if there is none.
	FindByBusinessID(ctx context.Context, businessID string) (Product, error)

	// FindByName returns the product with this exact name. It returns ErrNotFound if there is none.
	FindByName(ctx context.Context, name string) (Product, error)

	// FindByIDs returns the products with the given internal ids, for building an order snapshot.
	// Unknown ids are simply absent from the result.
	FindByIDs(ctx context.Context, ids []int64) ([]Product, error)

	// Search returns the products matching the criteria, ordered by name.
	Search(ctx context.Context, q ProductSearch) ([]Product, error)
}
