package backends

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// openmeteoBaseURI is the request wego builds for 36.8529,-75.978 over three
// days without a forecast model selected.
const openmeteoBaseURI = openmeteoURI +
	"latitude=36.8529&longitude=-75.978" +
	"&current=temperature_2m,apparent_temperature,is_day,weather_code,wind_direction_10m" +
	"&hourly=temperature_2m,apparent_temperature,weather_code,wind_direction_10m" +
	"&daily=weather_code,temperature_2m_max,apparent_temperature_max,sunrise,sunset" +
	"&timeformat=unixtime&forecast_days=3"

func TestOpenmeteoBuildURI(t *testing.T) {
	tests := []struct {
		name  string
		model string
		want  string
	}{
		{"no model", "", openmeteoBaseURI},
		{"named model", "ncep_hrrr_conus", openmeteoBaseURI + "&models=ncep_hrrr_conus"},
		{"model needing escaping", "best match", openmeteoBaseURI + "&models=best+match"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opmeteo := &openmeteoConfig{model: tt.model}
			got, err := opmeteo.buildURI("36.8529,-75.978", 3)
			if err != nil {
				t.Fatalf("buildURI() returned unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("buildURI() =\n\t%q\nwant\n\t%q", got, tt.want)
			}
		})
	}
}

// TestOpenmeteoBuildURINoModelParam guards against ever sending a models=
// parameter when the user did not ask for a specific model.
func TestOpenmeteoBuildURINoModelParam(t *testing.T) {
	opmeteo := &openmeteoConfig{}
	got, err := opmeteo.buildURI("36.8529,-75.978", 3)
	if err != nil {
		t.Fatalf("buildURI() returned unexpected error: %v", err)
	}
	if strings.Contains(got, "models=") {
		t.Errorf("buildURI() must not contain a models= parameter, got %q", got)
	}
}

// withMockGeocoder points openmeteoGeocodeURI at a test server serving body
// for the duration of the test, restoring the original value on cleanup.
func withMockGeocoder(t *testing.T, body string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	orig := openmeteoGeocodeURI
	openmeteoGeocodeURI = server.URL + "?"
	t.Cleanup(func() { openmeteoGeocodeURI = orig })
}

func TestOpenmeteoBuildURIGeocodesFreeTextLocation(t *testing.T) {
	withMockGeocoder(t, `{"results":[{"latitude":36.8529,"longitude":-75.978}]}`)

	opmeteo := &openmeteoConfig{}
	got, err := opmeteo.buildURI("Chesapeake, VA", 3)
	if err != nil {
		t.Fatalf("buildURI() returned unexpected error: %v", err)
	}
	if !strings.Contains(got, "latitude=36.8529") || !strings.Contains(got, "longitude=-75.978") {
		t.Errorf("buildURI() = %q, want it to contain geocoded latitude/longitude", got)
	}
}

func TestOpenmeteoBuildURIGeocodeNoResults(t *testing.T) {
	withMockGeocoder(t, `{"results":[]}`)

	opmeteo := &openmeteoConfig{}
	if _, err := opmeteo.buildURI("Nowhereville", 3); err == nil {
		t.Fatal("buildURI() with no geocoding results = nil error, want error")
	}
}

func TestOpenmeteoSetModel(t *testing.T) {
	opmeteo := &openmeteoConfig{}
	if err := opmeteo.SetModel("ecmwf_ifs025"); err != nil {
		t.Fatalf("SetModel() returned unexpected error: %v", err)
	}
	if opmeteo.model != "ecmwf_ifs025" {
		t.Errorf("model = %q, want %q", opmeteo.model, "ecmwf_ifs025")
	}
}

func TestOpenmeteoSetModelRejectsMultipleModels(t *testing.T) {
	opmeteo := &openmeteoConfig{model: "ecmwf_ifs025"}
	if err := opmeteo.SetModel("ncep_hrrr_conus,ecmwf_ifs025"); err == nil {
		t.Fatal("SetModel() accepted multiple models, want error")
	}
	if opmeteo.model != "ecmwf_ifs025" {
		t.Errorf("model = %q, want it left unchanged as %q", opmeteo.model, "ecmwf_ifs025")
	}
}
