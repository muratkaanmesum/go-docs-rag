package answer

import (
	"slices"
	"testing"

	"go-docs-rag/internal/retrieve"
)

func TestSources(t *testing.T) {
	excerpts := []retrieve.Result{{URL: "https://go.dev/doc/go1.21#slog"}, {URL: "https://go.dev/blog/slog"}}
	got := Sources("Added in Go 1.21 [2][1]. See also [1] and [7].", excerpts)
	want := []string{"[2] https://go.dev/blog/slog", "[1] https://go.dev/doc/go1.21#slog"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Sources(Refusal, excerpts); len(got) != 0 {
		t.Errorf("refusal cited %q", got)
	}
}

func TestGrounded(t *testing.T) {
	cases := []struct {
		name, answer string
		refused      bool
	}{
		{"cited", "Added in Go 1.21 [1].", false},
		{"partly covered", "Use log/slog [2]. For the rest: " + Refusal, false},
		{"plain refusal", Refusal, true},
		{"no citation", "GORM uses struct tags for relations.", true},
		{"only a made-up citation", "GORM uses struct tags [9].", true},
	}
	for _, c := range cases {
		if got := Refused(c.answer, 2); got != c.refused {
			t.Errorf("%s: Refused = %v, want %v", c.name, got, c.refused)
		}
		want := c.answer
		if c.refused {
			want = Refusal
		}
		if got := Grounded(c.answer, 2); got != want {
			t.Errorf("%s: Grounded = %q, want %q", c.name, got, want)
		}
	}
}
