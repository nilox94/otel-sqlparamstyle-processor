package main

import (
	"fmt"
	"regexp"

	_ "github.com/kr/pretty"
	"vitess.io/vitess/go/vt/sqlparser"
)

type DjangoSQLTransformer struct {
	*sqlparser.Parser
	DjangoPlaceholderRegex *regexp.Regexp
}

func NewDjangoSQLTransformer() *DjangoSQLTransformer {
	return &DjangoSQLTransformer{
		Parser: sqlparser.NewTestParser(),
		// DjangoPlaceholderRegex: regexp.MustCompile(`(%s|%\([^\)]+\)s)\b`),
		DjangoPlaceholderRegex: regexp.MustCompile(`%s\b`),
	}
}

// transformDjangoPlaceholders transforms Django placeholders to Standard SQL placeholders
// e.g. %s -> ?
func (t *DjangoSQLTransformer) TransformDjangoPlaceholders(sql string) string {
	return t.DjangoPlaceholderRegex.ReplaceAllLiteralString(sql, "?")
}

// e.g. ? -> %s
func (t *DjangoSQLTransformer) TransformToDjangoPlaceholders(sql string) string



func (t *DjangoSQLTransformer) Parse(sql string) (sqlparser.Statement, error) {
	stmt, _, err := t.Parse2(sql)
	return stmt, err
}

func (t *DjangoSQLTransformer) Parse2(sql string) (sqlparser.Statement, sqlparser.BindVars, error) {
	sql = t.TransformDjangoPlaceholders(sql)
	return t.Parser.Parse2(sql)
}

func TransFormAst(ast sqlparser.Statement) sqlparser.Statement {
	// This is a placeholder for any AST transformation logic if needed
	_ = sqlparser.VisitStatement(ast, func(node sqlparser.SQLNode) (bool, error) {
		// fmt.Println("Visiting node:", pretty.Sprint(ast))
		// buff := sqlparser.NewTrackedBuffer(nil)
		// node.Format(buff)
		// fmt.Println("node:", buff.String())
		switch n := node.(type) {
		case *sqlparser.ComparisonExpr:
			if n.Operator == sqlparser.InOp && n.Right.(sqlparser.ValTuple) != nil {
				shrinked := n.Right.(sqlparser.ValTuple)[:1]
				n.Right = shrinked
				// return true, nil
			}
			if n.Operator == sqlparser.InOp {
				return false, nil
			}
		}
		return true, nil
	})
	return ast
}

func main() {
	transformer := NewDjangoSQLTransformer()

	percIn := "SELECT * FROM x WHERE id IN (%s, %s, %s)"
	odbcIn := "SELECT * FROM x WHERE id IN (?, ?, ?)"
	// questionNumIn := "SELECT * FROM x WHERE id IN (?1, ?2, ?3)"
	// colonIn := "SELECT * FROM x WHERE id IN (:1, :2, :3)"
	// atIn := "SELECT * FROM x WHERE id IN (@1, @2, @3)"

	pass := 0
	fail := 0
	for _, sql := range []string{
		percIn,
		odbcIn,
		// questionNumIn,
		// colonIn,
		// atIn,
	} {
		fmt.Println("sql:", sql)
		if ast, vars, err := transformer.Parse2(sql); err != nil {
			fmt.Println(err)
			// fmt.Println(sql)
			fail++
		} else {
			// fmt.Println(pretty.Sprint(ast))
			pass++
			buff := sqlparser.NewTrackedBuffer(nil)
			ast.Format(buff)
			fmt.Println("parsed:", buff.String())
			fmt.Println("vars:", vars)

			buff2 := sqlparser.NewTrackedBuffer(nil)
			TransFormAst(ast).Format(buff2)
			fmt.Println("transformed:", buff2.String())
			// fmt.Println(pretty.Sprint(ast))
		}
		fmt.Println()
	}
	fmt.Printf("pass: %d, fail: %d\n", pass, fail)
}
