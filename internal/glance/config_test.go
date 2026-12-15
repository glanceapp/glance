package glance

import "testing"

func TestParseConfigVariables(t *testing.T) {
	t.Setenv("GLANCE_TEST_FIRST", "first")
	t.Setenv("GLANCE_TEST_SECOND", "second")

	tests := []struct {
		name     string
		contents string
		want     string
	}{
		{"single variable", "${GLANCE_TEST_FIRST}", "first"},
		{"variable in the middle of a string", "https://${GLANCE_TEST_FIRST}/path", "https://first/path"},
		{"escaped variable", `\${GLANCE_TEST_FIRST}`, "${GLANCE_TEST_FIRST}"},
		{"adjacent variables", "${GLANCE_TEST_FIRST}${GLANCE_TEST_SECOND}", "firstsecond"},
		{"adjacent variables in a URL", "https://${GLANCE_TEST_FIRST}${GLANCE_TEST_SECOND}", "https://firstsecond"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseConfigVariables([]byte(tt.contents))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("parseConfigVariables() = %q, want %q", got, tt.want)
			}
		})
	}
}
