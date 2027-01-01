package glance

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCustomAPIOptionsFloatOr(t *testing.T) {
	var options customAPIOptions
	if err := yaml.Unmarshal([]byte("{int: 5, negative: -3, zero: 0, float: 2.5, string: '5'}"), &options); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for key, want := range map[string]float64{
		"int":      5,
		"negative": -3,
		"zero":     0,
		"float":    2.5,
		"string":   1.5,
		"missing":  1.5,
	} {
		if got := options.FloatOr(key, 1.5); got != want {
			t.Errorf("FloatOr(%q) = %v, want %v", key, got, want)
		}
	}
}
