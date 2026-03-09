package sqlparamstyleprocessor

import (
	"testing"
)

func TestConfig_Validate(t *testing.T) {
	t.Run("empty attribute_keys returns error", func(t *testing.T) {
		cfg := &Config{AttributeKeys: nil}
		err := cfg.Validate()
		if err == nil {
			t.Error("Validate() expected error for empty attribute_keys")
		}
		cfg2 := &Config{AttributeKeys: []string{}}
		err2 := cfg2.Validate()
		if err2 == nil {
			t.Error("Validate() expected error for empty slice")
		}
	})

	t.Run("valid config returns nil", func(t *testing.T) {
		cfg := &Config{AttributeKeys: []string{"db.statement"}}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate() = %v, want nil", err)
		}
		cfg2 := &Config{AttributeKeys: []string{"db.statement", "custom.sql"}}
		if err := cfg2.Validate(); err != nil {
			t.Errorf("Validate() = %v, want nil", err)
		}
	})
}

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()
	c, ok := cfg.(*Config)
	if !ok {
		t.Fatalf("defaultConfig() type = %T, want *Config", cfg)
	}
	if len(c.AttributeKeys) == 0 {
		t.Error("defaultConfig() AttributeKeys should be non-empty")
	}
	if c.AttributeKeys[0] != "db.statement" {
		t.Errorf("defaultConfig() AttributeKeys[0] = %q, want db.statement", c.AttributeKeys[0])
	}
	if !c.NormalizeInClause {
		t.Error("defaultConfig() NormalizeInClause should be true")
	}
}
