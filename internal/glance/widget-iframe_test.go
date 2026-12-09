package glance

import "testing"

func TestIframeWidgetHeight(t *testing.T) {
	tests := []struct {
		name   string
		height int
		want   int
	}{
		{"default", 0, 300},
		{"minimum", 50, 50},
		{"below minimum", 49, 50},
		{"above minimum", 400, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := &iframeWidget{Source: "https://example.com"}
			widget.Height = tt.height

			if err := widget.initialize(); err != nil {
				t.Fatalf("initialize() returned an error: %v", err)
			}

			if widget.Height != tt.want {
				t.Errorf("Height = %d, want %d", widget.Height, tt.want)
			}
		})
	}
}
