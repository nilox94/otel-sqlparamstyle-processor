// Demo runs the PEP 249 paramstyle transformer on sample statements.
// See https://peps.python.org/pep-0249/#paramstyle
package main

import (
	"fmt"

	sqlparamstyleprocessor "github.com/nilox94/otel-sqlparamstyle-processor"
)

func main() {
	tr := sqlparamstyleprocessor.NewParamStyleTransformer(true)

	// All five PEP 249 paramstyles (same logical query, different placeholder styles)
	examples := []struct {
		paramstyle string
		sql        string
	}{
		{"qmark", "SELECT * FROM x WHERE id IN (?, ?, ?)"},
		{"numeric", "SELECT * FROM x WHERE id IN (:1, :2, :3)"},
		{"named", "SELECT * FROM x WHERE id IN (:a, :b, :c)"},
		{"format", "SELECT * FROM x WHERE id IN (%s, %s, %s)"},
		{"pyformat", "SELECT * FROM x WHERE id IN (%(id1)s, %(id2)s, %(id3)s)"},
	}

	fmt.Println("PEP 249 paramstyle normalization (IN clause shrunk)")
	fmt.Println("---")
	for _, ex := range examples {
		fmt.Printf("%s:\n  input:  %s\n", ex.paramstyle, ex.sql)
		normalized, ok := tr.Normalize(ex.sql)
		fmt.Printf("  output: %s  ok=%v\n\n", normalized, ok)
	}
}
