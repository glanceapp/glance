package glance

import (
	"strconv"
	"strings"
	"testing"
)

func TestSearchWidgetClearOnSearch(t *testing.T) {
	enabled := true
	disabled := false

	tests := []struct {
		name  string
		value *bool
		want  bool
	}{
		{"default keeps existing behavior", nil, true},
		{"explicit true", &enabled, true},
		{"explicit false", &disabled, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := &searchWidget{ClearOnSearch: tt.value}

			if err := widget.initialize(); err != nil {
				t.Fatalf("initialize() returned an error: %v", err)
			}

			if got := widget.ClearOnSearchEnabled(); got != tt.want {
				t.Errorf("ClearOnSearchEnabled() = %v, want %v", got, tt.want)
			}

			wantAttribute := `data-clear-on-search="` + strconv.FormatBool(tt.want) + `"`
			if html := string(widget.Render()); !strings.Contains(html, wantAttribute) {
				t.Errorf("rendered widget does not contain %s", wantAttribute)
			}
		})
	}
}
