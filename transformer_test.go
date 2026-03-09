package sqlparamstyleprocessor

import (
	"strings"
	"testing"
)

// PEP 249 paramstyles: qmark (?), numeric (:1), named (:name), format (%s), pyformat (%(name)s)
// https://peps.python.org/pep-0249/#paramstyle

func TestTransformParamPlaceholders(t *testing.T) {
	tr := NewParamStyleTransformer(false)

	t.Run("format (%s)", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT * FROM t WHERE id = %s")
		want := "SELECT * FROM t WHERE id = ?"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("format multiple %s", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT * FROM t WHERE a = %s AND b = %s")
		want := "SELECT * FROM t WHERE a = ? AND b = ?"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("pyformat %(name)s", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT * FROM t WHERE id = %(id)s AND name = %(name)s")
		want := "SELECT * FROM t WHERE id = ? AND name = ?"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("numeric :1, :2", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT * FROM t WHERE id = :1 AND name = :2")
		want := "SELECT * FROM t WHERE id = ? AND name = ?"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("named :name, :other", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT * FROM t WHERE id = :id AND name = :name")
		want := "SELECT * FROM t WHERE id = ? AND name = ?"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("qmark unchanged", func(t *testing.T) {
		in := "SELECT * FROM t WHERE id = ?"
		got := tr.TransformParamPlaceholders(in)
		if got != in {
			t.Errorf("qmark should be unchanged: got %q", got)
		}
	})

	t.Run(":: preserved (e.g. PostgreSQL cast)", func(t *testing.T) {
		got := tr.TransformParamPlaceholders("SELECT x::text FROM t WHERE id = :1")
		want := "SELECT x::text FROM t WHERE id = ?"
		if got != want {
			t.Errorf("got %q, want %q (:: must be preserved)", got, want)
		}
	})
}

func TestNormalize_allParamstyles(t *testing.T) {
	tr := NewParamStyleTransformer(true)

	tests := []struct {
		name string
		sql  string
	}{
		{"qmark", "SELECT * FROM x WHERE id IN (?, ?, ?)"},
		{"numeric", "SELECT * FROM x WHERE id IN (:1, :2, :3)"},
		{"named", "SELECT * FROM x WHERE id IN (:a, :b, :c)"},
		{"format", "SELECT * FROM x WHERE id IN (%s, %s, %s)"},
		{"pyformat", "SELECT * FROM x WHERE id IN (%(id1)s, %(id2)s, %(id3)s)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			normalized, ok := tr.Normalize(tt.sql)
			if !ok {
				t.Fatalf("Normalize() ok = false")
			}
			if normalized == tt.sql {
				t.Errorf("Normalize() should have changed SQL (at least IN shrink or placeholder)")
			}
			if !strings.Contains(normalized, "in") {
				t.Errorf("normalized = %q, expected to contain 'in'", normalized)
			}
		})
	}
}

func TestNormalize_simpleSelect(t *testing.T) {
	tr := NewParamStyleTransformer(true)
	in := "SELECT * FROM users WHERE id = %s"
	normalized, ok := tr.Normalize(in)
	if !ok {
		t.Fatalf("Normalize() ok = false")
	}
	if normalized == in {
		t.Errorf("Normalize() should have changed SQL")
	}
}

func TestNormalize_invalidSQL(t *testing.T) {
	tr := NewParamStyleTransformer(true)
	in := "NOT VALID SQL {{{"
	normalized, ok := tr.Normalize(in)
	if ok {
		t.Error("Normalize() ok = true, want false for invalid SQL")
	}
	if normalized != in {
		t.Errorf("Normalize() = %q, want original when parse fails", normalized)
	}
}

func TestNormalize_normalizeInClauseFalse(t *testing.T) {
	tr := NewParamStyleTransformer(false)
	in := "SELECT * FROM x WHERE id IN (?, ?, ?)"
	normalized, ok := tr.Normalize(in)
	if !ok {
		t.Fatalf("Normalize() ok = false")
	}
	if len(normalized) == 0 {
		t.Error("Normalize() returned empty string")
	}
}
