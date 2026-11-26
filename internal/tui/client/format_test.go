package client

import "testing"

func TestEuros(t *testing.T) {
	for cents, want := range map[int64]string{
		0: "0,00 €", 5: "0,05 €", 99: "0,99 €", 100: "1,00 €", 1200: "12,00 €", 10000: "100,00 €", 123456: "1234,56 €", -250: "-2,50 €",
	} {
		if got := euros(cents); got != want {
			t.Errorf("euros(%d) = %q, want %q", cents, got, want)
		}
	}
}

func TestTruncate(t *testing.T) {
	for _, tc := range []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"}, {"exactly10!", 10, "exactly10!"}, {"a very long name", 8, "a very …"}, {"été indien", 5, "été …"}, {"abc", 1, "a"},
	} {
		if got := truncate(tc.in, tc.n); got != tc.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
		}
	}
}

func TestWindowKeepsTheCursorVisible(t *testing.T) {
	for _, tc := range []struct{ cursor, total, size, start, end int }{
		{0, 5, 10, 0, 5}, {0, 30, 10, 0, 10}, {15, 30, 10, 10, 20}, {29, 30, 10, 20, 30}, {3, 30, 10, 0, 10},
	} {
		start, end := window(tc.cursor, tc.total, tc.size)
		if start != tc.start || end != tc.end {
			t.Errorf("window(%d, %d, %d) = %d..%d, want %d..%d", tc.cursor, tc.total, tc.size, start, end, tc.start, tc.end)
		}
		if tc.cursor < start || tc.cursor >= end {
			t.Errorf("the cursor %d must be inside %d..%d", tc.cursor, start, end)
		}
	}
}
