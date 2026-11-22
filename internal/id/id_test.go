package id

import (
	"regexp"
	"strings"
	"testing"
)

var format = regexp.MustCompile(`^(PDT|BSK|CMD)-[0-9A-HJKMNP-TV-Z]{6}$`)

func TestNewFormatAndPrefix(t *testing.T) {
	tests := []struct {
		name   string
		gen    func() string
		prefix string
	}{
		{"product", NewProduct, "PDT-"},
		{"cart", NewCart, "BSK-"},
		{"order", NewOrder, "CMD-"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 1000; i++ {
				got := tc.gen()
				if !format.MatchString(got) {
					t.Fatalf("%q does not match the expected format", got)
				}
				if !strings.HasPrefix(got, tc.prefix) {
					t.Fatalf("%q does not start with %q", got, tc.prefix)
				}
				if strings.ContainsAny(got[4:], "ILOU") {
					t.Fatalf("%q contains a forbidden letter", got)
				}
			}
		})
	}
}

// Six characters give 2^30 (about 1.07 billion) values. By the birthday
// paradox, 100,000 draws are expected to contain about n²/(2N) ≈ 4.7 repeated
// values, so "no collision" would be a flaky test. That is also why callers
// must retry on a unique-constraint violation. The test only checks that
// repeats are rare: more than 25 would be astronomically unlikely.
func TestNewIsRandomEnough(t *testing.T) {
	const draws = 100_000
	seen := make(map[string]struct{}, draws)
	duplicates := 0
	counts := map[byte]int{}

	for i := 0; i < draws; i++ {
		got := NewProduct()
		if _, dup := seen[got]; dup {
			duplicates++
		}
		seen[got] = struct{}{}
		for j := 4; j < len(got); j++ {
			counts[got[j]]++
		}
	}
	if duplicates > 25 {
		t.Errorf("%d duplicates in %d draws, far more than the ~5 expected", duplicates, draws)
	}

	// Every symbol should appear about draws*6/32 = 18,750 times (std. dev. ≈ 134).
	want := draws * suffixLength / len(alphabet)
	for i := 0; i < len(alphabet); i++ {
		c := counts[alphabet[i]]
		if c < want*95/100 || c > want*105/100 {
			t.Errorf("symbol %q appeared %d times, expected about %d", alphabet[i], c, want)
		}
	}
	if len(counts) != len(alphabet) {
		t.Errorf("only %d of %d symbols were drawn", len(counts), len(alphabet))
	}
}
