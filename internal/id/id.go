package id

import "crypto/rand"

// alphabet is the Crockford base32 alphabet: 32 symbols, so one random byte
// reduced with & 31 is perfectly uniform (256 is a multiple of 32).
const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

const suffixLength = 6

// Business ID prefixes.
const (
	ProductPrefix = "PDT"
	CartPrefix    = "BSK"
	OrderPrefix   = "CMD"
)

// New returns prefix + "-" + six random Crockford base32 characters.
func New(prefix string) string {
	var b [suffixLength]byte
	// Since Go 1.24, rand.Read never returns an error and always fills the slice.
	_, _ = rand.Read(b[:])

	out := make([]byte, 0, len(prefix)+1+suffixLength)
	out = append(out, prefix...)
	out = append(out, '-')
	for _, v := range b {
		out = append(out, alphabet[v&31])
	}
	return string(out)
}

// NewProduct returns a new product ID (PDT-XXXXXX).
func NewProduct() string { return New(ProductPrefix) }

// NewCart returns a new basket ID (BSK-XXXXXX).
func NewCart() string { return New(CartPrefix) }

// NewOrder returns a new order ID (CMD-XXXXXX).
func NewOrder() string { return New(OrderPrefix) }
