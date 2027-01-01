package glance

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestWeatherForecastData(t *testing.T) {
	transport := defaultHTTPClient.Transport
	t.Cleanup(func() { defaultHTTPClient.Transport = transport })

	for _, tc := range []struct {
		name                           string
		sunrise, sunset, precipitation int
		wantErr                        bool
	}{
		{"complete", 1, 1, 24, false},
		{"missing sunrise", 0, 1, 24, true},
		{"missing sunset", 1, 0, 24, true},
		{"short precipitation series", 1, 1, 23, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var forecast openMeteoWeatherResponseJson
			forecast.Daily.Sunrise = make([]int64, tc.sunrise)
			forecast.Daily.Sunset = make([]int64, tc.sunset)
			forecast.Hourly.Temperature = make([]float64, 24)
			forecast.Hourly.PrecipitationProbability = make([]int, tc.precipitation)
			body, err := json.Marshal(forecast)
			if err != nil {
				t.Fatal(err)
			}

			defaultHTTPClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(body)),
					Request:    r,
				}, nil
			})

			place := &openMeteoPlaceResponseJson{Timezone: "UTC", location: time.UTC}
			got, err := fetchWeatherForOpenMeteoPlace(place, "metric")
			if tc.wantErr {
				if !errors.Is(err, errNoContent) {
					t.Fatalf("expected errNoContent, got %v", err)
				}
			} else if err != nil || len(got.Columns) != 12 {
				t.Fatalf("expected 12 forecast columns, got %v, %v", got, err)
			}
		})
	}
}
