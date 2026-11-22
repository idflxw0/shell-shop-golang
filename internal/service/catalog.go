package service

import (
	"context"
	"errors"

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
