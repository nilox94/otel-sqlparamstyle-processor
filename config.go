package sqlparamstyleprocessor

import (
	"errors"

	"go.opentelemetry.io/collector/component"
)

// Config defines the configuration for the processor.
type Config struct {
	// AttributeKeys lists span attribute keys that may contain parameterized SQL (e.g. db.statement).
	// Values are normalized for grouping: all PEP 249 paramstyles (qmark, numeric, named, format, pyformat) -> canonical form,
	// and optionally IN (a,b,c) -> IN (?). See https://peps.python.org/pep-0249/#paramstyle
	AttributeKeys []string `mapstructure:"attribute_keys"`

	// NormalizeInClause when true reduces IN (a, b, c) to IN (?) in the normalized form for better grouping.
	NormalizeInClause bool `mapstructure:"normalize_in_clause"`
}

// Validate checks if the configuration is valid.
func (cfg *Config) Validate() error {
	if len(cfg.AttributeKeys) == 0 {
		return errors.New("attribute_keys must contain at least one key")
	}
	return nil
}

// defaultConfig returns default configuration values.
func defaultConfig() component.Config {
	return &Config{
		AttributeKeys:     []string{"db.statement"},
		NormalizeInClause: true,
	}
}
