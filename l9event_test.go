package l9format

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestGeoPoint_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		point GeoPoint
		want  string
	}{
		{
			name:  "zero value",
			point: GeoPoint{},
			want:  `{"lat":0.0,"lon":0.0}`,
		},
		{
			name:  "positive whole numbers",
			point: GeoPoint{Latitude: 48, Longitude: 2},
			want:  `{"lat":48.0,"lon":2.0}`,
		},
		{
			name:  "negative whole numbers",
			point: GeoPoint{Latitude: -33, Longitude: -70},
			want:  `{"lat":-33.0,"lon":-70.0}`,
		},
		{
			name:  "fractional values",
			point: GeoPoint{Latitude: 48.8566, Longitude: 2.3522},
			want:  `{"lat":48.8566,"lon":2.3522}`,
		},
		{
			name:  "mixed whole and fractional",
			point: GeoPoint{Latitude: 48, Longitude: 2.3522},
			want:  `{"lat":48.0,"lon":2.3522}`,
		},
		{
			name:  "scientific notation",
			point: GeoPoint{Latitude: 1e-7, Longitude: 1e21},
			want:  `{"lat":1e-7,"lon":1e+21}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.point)
			if err != nil {
				t.Fatalf("json.Marshal(%+v) failed: %v", tc.point, err)
			}
			if string(got) != tc.want {
				t.Errorf("json.Marshal(%+v) = %s, want %s", tc.point, got, tc.want)
			}

			gotPtr, err := json.Marshal(&tc.point)
			if err != nil {
				t.Fatalf("json.Marshal(&%+v) failed: %v", tc.point, err)
			}
			if string(gotPtr) != tc.want {
				t.Errorf("json.Marshal(&%+v) = %s, want %s", tc.point, gotPtr, tc.want)
			}
		})
	}
}

func TestGeoPoint_MarshalJSON_InvalidFloats(t *testing.T) {
	tests := []struct {
		name  string
		point GeoPoint
	}{
		{name: "NaN latitude", point: GeoPoint{Latitude: math.NaN()}},
		{name: "NaN longitude", point: GeoPoint{Longitude: math.NaN()}},
		{name: "positive Inf latitude", point: GeoPoint{Latitude: math.Inf(1)}},
		{name: "negative Inf longitude", point: GeoPoint{Longitude: math.Inf(-1)}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.point)
			if err == nil {
				t.Fatalf("json.Marshal(%+v) = %s, want error", tc.point, got)
			}
		})
	}
}

func TestGeoPoint_RoundTrip(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantPoint GeoPoint
		wantJSON  string
	}{
		{
			name:      "zero integer input",
			input:     `{"lat":0,"lon":0}`,
			wantPoint: GeoPoint{Latitude: 0, Longitude: 0},
			wantJSON:  `{"lat":0.0,"lon":0.0}`,
		},
		{
			name:      "zero float input",
			input:     `{"lat":0.0,"lon":0.0}`,
			wantPoint: GeoPoint{Latitude: 0, Longitude: 0},
			wantJSON:  `{"lat":0.0,"lon":0.0}`,
		},
		{
			name:      "whole integer input",
			input:     `{"lat":48,"lon":2}`,
			wantPoint: GeoPoint{Latitude: 48, Longitude: 2},
			wantJSON:  `{"lat":48.0,"lon":2.0}`,
		},
		{
			name:      "fractional input",
			input:     `{"lat":48.8566,"lon":2.3522}`,
			wantPoint: GeoPoint{Latitude: 48.8566, Longitude: 2.3522},
			wantJSON:  `{"lat":48.8566,"lon":2.3522}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var p GeoPoint
			if err := json.Unmarshal([]byte(tc.input), &p); err != nil {
				t.Fatalf("json.Unmarshal(%s) failed: %v", tc.input, err)
			}
			if p != tc.wantPoint {
				t.Errorf("json.Unmarshal(%s) = %+v, want %+v", tc.input, p, tc.wantPoint)
			}
			got, err := json.Marshal(p)
			if err != nil {
				t.Fatalf("json.Marshal(%+v) failed: %v", p, err)
			}
			if string(got) != tc.wantJSON {
				t.Errorf("re-marshal %+v = %s, want %s", p, got, tc.wantJSON)
			}
		})
	}
}

func TestL9Event_MarshalJSON_GeoPoint(t *testing.T) {
	event := L9Event{}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("json.Marshal(L9Event{}) failed: %v", err)
	}

	wantLoc := `"location":{"lat":0.0,"lon":0.0}`
	if !strings.Contains(string(data), wantLoc) {
		t.Errorf("marshaled L9Event missing %s:\n%s", wantLoc, data)
	}

	var decoded struct {
		GeoIp struct {
			Location json.RawMessage `json:"location"`
		} `json:"geoip"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(L9Event) failed: %v", err)
	}
	if string(decoded.GeoIp.Location) != `{"lat":0.0,"lon":0.0}` {
		t.Errorf("geoip.location = %s, want {\"lat\":0.0,\"lon\":0.0}", decoded.GeoIp.Location)
	}
}
