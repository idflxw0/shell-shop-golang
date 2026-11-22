package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// CatalogService implements the use cases around products.
type CatalogService struct {
	products domain.ProductRepository
}

// NewCatalogService builds a CatalogService from its repository.
func NewCatalogService(products domain.ProductRepository) *CatalogService {
	return &CatalogService{products: products}
}

// Limits applied to a new product.
const (
	maxProductNameLength        = 200
	maxProductCategoryLength    = 100
	maxProductDescriptionLength = 2000
	// maxPriceHTCents (10 million euros) keeps the TTC computation far from overflowing.
	maxPriceHTCents = 1_000_000_000
)

func invalidInput(format string, args ...any) error {
	return fmt.Errorf("%w: %s", domain.ErrInvalidInput, fmt.Sprintf(format, args...))
}

// Create validates and stores a new product (the repository generates its PDT- id).
func (s *CatalogService) Create(ctx context.Context, in domain.NewProduct) (domain.Product, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Category = strings.TrimSpace(in.Category)

	switch {
	case in.Name == "":
		return domain.Product{}, invalidInput("name is required")
	case utf8.RuneCountInString(in.Name) > maxProductNameLength:
		return domain.Product{}, invalidInput("name must have at most %d characters", maxProductNameLength)
	case utf8.RuneCountInString(in.Category) > maxProductCategoryLength:
		return domain.Product{}, invalidInput("category must have at most %d characters", maxProductCategoryLength)
	case utf8.RuneCountInString(in.Description) > maxProductDescriptionLength:
		return domain.Product{}, invalidInput("description must have at most %d characters", maxProductDescriptionLength)
	case in.PriceHTCents < 0:
		return domain.Product{}, invalidInput("price_ht_cents must not be negative")
	case in.PriceHTCents > maxPriceHTCents:
		return domain.Product{}, invalidInput("price_ht_cents must be at most %d", maxPriceHTCents)
	}
	return s.products.Create(ctx, in)
}

// GetByBusinessID returns a product by its PDT- id (case-insensitive). It returns ErrNotFound if there is none.
func (s *CatalogService) GetByBusinessID(ctx context.Context, businessID string) (domain.Product, error) {
	return s.products.FindByBusinessID(ctx, strings.ToUpper(strings.TrimSpace(businessID)))
}

// Search returns the products matching the criteria, ordered by name.
func (s *CatalogService) Search(ctx context.Context, q domain.ProductSearch) ([]domain.Product, error) {
	if q.MinPriceTTC != nil && *q.MinPriceTTC < 0 {
		return nil, invalidInput("min_price must not be negative")
	}
	if q.MaxPriceTTC != nil && *q.MaxPriceTTC < 0 {
		return nil, invalidInput("max_price must not be negative")
	}
	if q.MinPriceTTC != nil && q.MaxPriceTTC != nil && *q.MinPriceTTC > *q.MaxPriceTTC {
		return nil, invalidInput("min_price must not be greater than max_price")
	}
	return s.products.Search(ctx, q)
}

// sampleProducts is the demo catalog created by SeedSamples: a few categories,
// varied prices, and several round TTC values (HT 8333 → 100.00, 2500 → 30.00,
// 5000 → 60.00, 1000 → 12.00) so a search by TTC price is easy to demonstrate.
var sampleProducts = []domain.NewProduct{
	{Name: "Mechanical keyboard", Description: "Hot-swappable switches, tactile and clicky", Category: "Hardware", PriceHTCents: 8333},
	{Name: "Raspberry Pi 5 kit", Description: "Board, case, power supply and SD card", Category: "Hardware", PriceHTCents: 9500},
	{Name: "USB-C cable", Description: "1 m braided cable, 100 W charging", Category: "Hardware", PriceHTCents: 1000},
	{Name: "Monitor arm", Description: "Gas-spring arm for screens up to 32 inches", Category: "Hardware", PriceHTCents: 6500},
	{Name: "sudo hoodie", Description: "Warm cotton hoodie: with great power comes great responsibility", Category: "Clothing", PriceHTCents: 4500},
	{Name: "404 socks", Description: "Socks not found, so you wear these instead", Category: "Clothing", PriceHTCents: 1200},
	{Name: "git commit mug", Description: "Ceramic mug, 33 cl, dishwasher safe", Category: "Accessories", PriceHTCents: 1500},
	{Name: "Terminal sticker pack", Description: "20 vinyl stickers for your laptop", Category: "Accessories", PriceHTCents: 500},
	{Name: "Desk mat", Description: "Large felt mat, 90 x 40 cm", Category: "Accessories", PriceHTCents: 2500},
	{Name: "The Go Programming Language", Description: "Donovan and Kernighan, the reference book", Category: "Books", PriceHTCents: 3800},
	{Name: "Shell scripting notebook", Description: "Dot-grid notebook, 192 pages", Category: "Books", PriceHTCents: 800},
}

// SeedSamples creates the demo products that do not exist yet (matched by name)
// and returns how many it created, so running it again adds nothing.
func (s *CatalogService) SeedSamples(ctx context.Context) (int, error) {
	created := 0
	for _, p := range sampleProducts {
		_, err := s.products.FindByName(ctx, p.Name)
		if err == nil {
			continue
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return created, err
		}
		if _, err := s.products.Create(ctx, p); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}
