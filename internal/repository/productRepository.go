package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/id"
)

// ProductRepo reads and writes the products table.
type ProductRepo struct {
	db *sql.DB
}

// NewProductRepo returns a ProductRepo that uses the given connection.
func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

const productColumns = `id, business_id, name, description, category, price_ht_cents, price_ttc_cents, created_at`

// rowScanner is implemented by *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanProduct(row rowScanner) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.BusinessID, &p.Name, &p.Description, &p.Category,
		&p.PriceHTCents, &p.PriceTTCCents, &p.CreatedAt)
	return p, err
}

// Create inserts a product with a freshly generated PDT- business ID. If the
// generated ID collides with an existing one, it tries again with a new one.
func (r *ProductRepo) Create(ctx context.Context, np domain.NewProduct) (domain.Product, error) {
	const query = `INSERT INTO products (business_id, name, description, category, price_ht_cents)
		VALUES ($1, $2, $3, $4, $5) RETURNING ` + productColumns

	for attempt := 0; attempt < maxIDAttempts; attempt++ {
		p, err := scanProduct(conn(ctx, r.db).QueryRowContext(ctx, query,
			id.NewProduct(), np.Name, np.Description, np.Category, np.PriceHTCents))
		if isUniqueViolation(err, "products_business_id_key") {
			continue
		}
		if err != nil {
			return domain.Product{}, err
		}
		return p, nil
	}
	return domain.Product{}, errors.New("could not generate a unique product id")
}

func (r *ProductRepo) findOne(ctx context.Context, where string, arg any) (domain.Product, error) {
	p, err := scanProduct(conn(ctx, r.db).QueryRowContext(ctx, `SELECT `+productColumns+` FROM products WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

// FindByID returns a product by its internal id. It returns ErrNotFound if there is none.
func (r *ProductRepo) FindByID(ctx context.Context, id int64) (domain.Product, error) {
	return r.findOne(ctx, "id = $1", id)
}

// FindByBusinessID returns a product by its PDT- id. It returns ErrNotFound if there is none.
func (r *ProductRepo) FindByBusinessID(ctx context.Context, businessID string) (domain.Product, error) {
	return r.findOne(ctx, "business_id = $1", businessID)
}

// FindByName returns the product with this exact name. It returns ErrNotFound if there is none.
func (r *ProductRepo) FindByName(ctx context.Context, name string) (domain.Product, error) {
	return r.findOne(ctx, "name = $1", name)
}

// FindByIDs returns the products with the given internal ids. Unknown ids are absent from the result.
func (r *ProductRepo) FindByIDs(ctx context.Context, ids []int64) ([]domain.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, v := range ids {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = v
	}
	return r.queryProducts(ctx, `SELECT `+productColumns+` FROM products WHERE id IN (`+strings.Join(placeholders, ",")+`) ORDER BY id`, args...)
}

// maxSearchResults caps the size of a search result.
const maxSearchResults = 200

// likeEscaper escapes the characters that are special in a LIKE pattern, so
// that a search for "100%" looks for those characters literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Search returns the products matching the criteria, ordered by name.
func (r *ProductRepo) Search(ctx context.Context, s domain.ProductSearch) ([]domain.Product, error) {
	var (
		conditions []string
		args       []any
	)
	// add registers an argument and returns its placeholder, e.g. "$3".
	add := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	if q := strings.TrimSpace(s.Q); q != "" {
		pattern := add("%" + likeEscaper.Replace(q) + "%")
		match := fmt.Sprintf("(name ILIKE %[1]s OR description ILIKE %[1]s OR category ILIKE %[1]s", pattern)
		// A number also matches a price in cents, HT or TTC.
		if n, err := strconv.ParseInt(q, 10, 64); err == nil {
			price := add(n)
			match += fmt.Sprintf(" OR price_ht_cents = %[1]s OR price_ttc_cents = %[1]s", price)
		}
		conditions = append(conditions, match+")")
	}
	if s.Category != "" {
		conditions = append(conditions, "category = "+add(s.Category))
	}
	if s.MinPriceTTC != nil {
		conditions = append(conditions, "price_ttc_cents >= "+add(*s.MinPriceTTC))
	}
	if s.MaxPriceTTC != nil {
		conditions = append(conditions, "price_ttc_cents <= "+add(*s.MaxPriceTTC))
	}

	query := `SELECT ` + productColumns + ` FROM products`
	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, " AND ")
	}
	query += fmt.Sprintf(` ORDER BY name, id LIMIT %d`, maxSearchResults)

	return r.queryProducts(ctx, query, args...)
}

func (r *ProductRepo) queryProducts(ctx context.Context, query string, args ...any) ([]domain.Product, error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

var _ domain.ProductRepository = (*ProductRepo)(nil)
