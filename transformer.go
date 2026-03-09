package sqlparamstyleprocessor

import (
	"regexp"
	"strings"

	"vitess.io/vitess/go/vt/sqlparser"
)

// ParamStyleTransformer normalizes SQL from any PEP 249 paramstyle to a canonical form
// for parsing and grouping. See https://peps.python.org/pep-0249/#paramstyle
//
// Supported paramstyles:
//   - qmark:     ...WHERE name=?         (pass-through, already parseable)
//   - numeric:   ...WHERE name=:1        -> ?
//   - named:     ...WHERE name=:name     -> ?
//   - format:    ...WHERE name=%s        -> ?
//   - pyformat:  ...WHERE name=%(name)s  -> ?
type ParamStyleTransformer struct {
	parser            *sqlparser.Parser
	formatRe          *regexp.Regexp // %s (format)
	pyformatRe        *regexp.Regexp // %(name)s (pyformat)
	numericNamedRe    *regexp.Regexp // :1, :name (numeric, named); applied after protecting ::
	normalizeInClause bool
}

const doubleColonSentinel = "\x00\x00DBLCOLON\x00\x00"

// NewParamStyleTransformer creates a transformer that normalizes all PEP 249 paramstyles.
func NewParamStyleTransformer(normalizeInClause bool) *ParamStyleTransformer {
	return &ParamStyleTransformer{
		parser:            sqlparser.NewTestParser(),
		formatRe:          regexp.MustCompile(`%s\b`),
		pyformatRe:        regexp.MustCompile(`%\([a-zA-Z_][a-zA-Z0-9_]*\)s\b`),
		numericNamedRe:    regexp.MustCompile(`:(?:\d+|[a-zA-Z_][a-zA-Z0-9_]*)`),
		normalizeInClause: normalizeInClause,
	}
}

// NewDjangoSQLTransformer is an alias for NewParamStyleTransformer (PEP 249 format/pyformat).
// Deprecated: use NewParamStyleTransformer for PEP 249–compliant handling of all paramstyles.
func NewDjangoSQLTransformer(normalizeInClause bool) *ParamStyleTransformer {
	return NewParamStyleTransformer(normalizeInClause)
}

// TransformParamPlaceholders converts all PEP 249 placeholder styles to ? for parsing.
// Protects :: (e.g. PostgreSQL cast) from being treated as named/numeric.
func (t *ParamStyleTransformer) TransformParamPlaceholders(sql string) string {
	// Protect :: so we don't replace the second : in :1 or :name
	s := strings.ReplaceAll(sql, "::", doubleColonSentinel)
	s = t.formatRe.ReplaceAllLiteralString(s, "?")
	s = t.pyformatRe.ReplaceAllLiteralString(s, "?")
	s = t.numericNamedRe.ReplaceAllLiteralString(s, "?")
	s = strings.ReplaceAll(s, doubleColonSentinel, "::")
	return s
}

// TransformDjangoPlaceholders is an alias for TransformParamPlaceholders.
// Deprecated: use TransformParamPlaceholders.
func (t *ParamStyleTransformer) TransformDjangoPlaceholders(sql string) string {
	return t.TransformParamPlaceholders(sql)
}

// Normalize parses the SQL, optionally shrinks IN (...), and returns normalized SQL.
// If parsing or formatting fails, returns the original sql and false.
func (t *ParamStyleTransformer) Normalize(sql string) (normalized string, ok bool) {
	withPlaceholders := t.TransformParamPlaceholders(sql)
	stmt, _, err := t.parser.Parse2(withPlaceholders)
	if err != nil {
		return sql, false
	}
	if t.normalizeInClause {
		stmt = transformASTShrinkIn(stmt)
	}
	buf := sqlparser.NewTrackedBuffer(nil)
	stmt.Format(buf)
	return buf.String(), true
}

// transformASTShrinkIn reduces IN (a, b, c) to IN (?) for grouping.
func transformASTShrinkIn(ast sqlparser.Statement) sqlparser.Statement {
	_ = sqlparser.VisitStatement(ast, func(node sqlparser.SQLNode) (bool, error) {
		switch n := node.(type) {
		case *sqlparser.ComparisonExpr:
			if n.Operator == sqlparser.InOp {
				if tuple, ok := n.Right.(sqlparser.ValTuple); ok && tuple != nil && len(tuple) > 0 {
					n.Right = sqlparser.ValTuple{tuple[0]}
				}
				return false, nil
			}
		}
		return true, nil
	})
	return ast
}
