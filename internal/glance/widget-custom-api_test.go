package glance

import "testing"

func TestCustomAPIWidgetTimeOnly(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
	}{
		{"parse", `{{ "17:08:09" | parseTime "TimeOnly" | formatTime "03:04 PM" }}`, "05:08 PM"},
		{"parse local", `{{ "17:08:09" | parseLocalTime "timeonly" | formatTime "15:04" }}`, "17:08"},
		{"format", `{{ "2026-08-17 07:08:09" | parseTime "DateTime" | formatTime "TimeOnly" }}`, "07:08:09"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := &customAPIWidget{Template: tt.template}
			if err := widget.initialize(); err != nil {
				t.Fatal(err)
			}

			widget.update(t.Context())
			if got := string(widget.CompiledHTML); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}
		})
	}
}
