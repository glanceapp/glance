package glance

import (
	"testing"
	"time"
)

func TestCustomAPIWidgetUnixTime(t *testing.T) {
	local := time.Local
	t.Cleanup(func() { time.Local = local })
	time.Local = time.FixedZone("UTC+05:30", 5*60*60+30*60)

	for _, tt := range []struct {
		name     string
		template string
		want     string
	}{
		{"UTC", `{{ "1700000000" | parseTime "unix" | formatTime "DateTime" }}`, "2023-11-14 22:13:20"},
		{"local", `{{ "1700000000" | parseLocalTime "unix" | formatTime "DateTime" }}`, "2023-11-15 03:43:20"},
		{"invalid UTC", `{{ "invalid" | parseTime "unix" | formatTime "DateTime" }}`, "1970-01-01 00:00:00"},
		{"invalid local", `{{ "invalid" | parseLocalTime "unix" | formatTime "DateTime" }}`, "1970-01-01 05:30:00"},
	} {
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
