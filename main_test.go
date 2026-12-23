package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestParseUnitNumber(t *testing.T) {
	cases := []struct {
		input string
		want  float64
	}{
		{"-91dBm", -91},
		{"10MHz", 10},
		{"3dB", 3},
	}

	for _, c := range cases {
		got := parseUnitNumber(c.input)
		if got == nil {
			t.Fatalf("expected value for %q", c.input)
		}
		if *got != c.want {
			t.Fatalf("parseUnitNumber(%q)=%v want %v", c.input, *got, c.want)
		}
	}
}

func TestParseKeyedValues(t *testing.T) {
	got := parseKeyedValues("DL:6400 UL:24400")
	if got["DL"] == nil || got["UL"] == nil {
		t.Fatalf("expected DL and UL to be parsed")
	}
	if *got["DL"] != 6400 {
		t.Fatalf("DL=%v want 6400", *got["DL"])
	}
	if *got["UL"] != 24400 {
		t.Fatalf("UL=%v want 24400", *got["UL"])
	}
}

func TestSanitizeLabel(t *testing.T) {
	got := sanitizeLabel("TM[4]")
	want := "tm_4_"
	if got != want {
		t.Fatalf("sanitizeLabel=%q want %q", got, want)
	}
}

// The exporter must ask the router at ROUTER_URL, not a fixed address.
func TestCollectUsesRouterURL(t *testing.T) {
	var paths []string
	router := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case signalPath:
			fmt.Fprint(w, `<response><rsrp>-95dBm</rsrp><band>20</band><cell_id>1</cell_id></response>`)
		case trafficPath:
			fmt.Fprint(w, `<response><TotalDownload>1234</TotalDownload></response>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer router.Close()

	registry := prometheus.NewRegistry()
	registry.MustRegister(newExporter(router.URL+"/", time.Second))
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}

	values := map[string]float64{}
	for _, family := range families {
		for _, m := range family.GetMetric() {
			name := family.GetName()
			for _, label := range m.GetLabel() {
				if label.GetName() == "metric" {
					name += "/" + label.GetValue()
				}
			}
			values[name] = m.GetGauge().GetValue()
		}
	}

	if len(paths) != 2 || paths[0] != signalPath || paths[1] != trafficPath {
		t.Fatalf("router got requests %v, want %s and %s", paths, signalPath, trafficPath)
	}
	for name, want := range map[string]float64{
		"huawei_b525_exporter_scrape_error":              0,
		"huawei_b525_signal_value/rsrp_dbm":              -95,
		"huawei_b525_traffic_value/total_download_bytes": 1234,
	} {
		if got, ok := values[name]; !ok || got != want {
			t.Errorf("%s = %v (present %v), want %v", name, got, ok, want)
		}
	}
}
