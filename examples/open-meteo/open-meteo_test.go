package main

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/koct9i/cli"
	"github.com/koct9i/cli/jsonr"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRequestInputs(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want url.Values
	}{
		{name: "defaults"},
		{
			name: "flags",
			args: []string{"--latitude", "51.5072", "--longitude", "-0.1276",
				"--current", "temperature_2m,wind_speed_10m", "--hourly", "rain",
				"--hourly", "snowfall", "--daily", "temperature_2m_max",
				"--forecast-days", "3", "--timezone", "Europe/London"},
			want: url.Values{
				"latitude": {"51.5072"}, "longitude": {"-0.1276"},
				"current": {"temperature_2m,wind_speed_10m"}, "hourly": {"rain,snowfall"},
				"daily": {"temperature_2m_max"}, "forecast_days": {"3"}, "timezone": {"Europe/London"},
			},
		},
		{
			name: "relaxed JSON",
			args: []string{"latitude:40.7128", "longitude:-74.0060",
				"hourly:[temperature_2m precipitation_probability]", "temperature_unit:fahrenheit",
				"wind_speed_unit:mph", "precipitation_unit:inch", "past_days:2",
				"start_date:2026-12-06", "end_date:2026-12-07"},
			want: url.Values{
				"latitude": {"40.7128"}, "longitude": {"-74.006"},
				"hourly":           {"temperature_2m,precipitation_probability"},
				"temperature_unit": {"fahrenheit"}, "wind_speed_unit": {"mph"},
				"precipitation_unit": {"inch"}, "past_days": {"2"},
				"start_date": {"2026-12-06"}, "end_date": {"2026-12-07"},
			},
		},
		{
			name: "standard JSON",
			args: []string{`{"latitude":35.6762,"longitude":139.6503,"daily":["temperature_2m_max","temperature_2m_min"]}`},
			want: url.Values{
				"latitude": {"35.6762"}, "longitude": {"139.6503"},
				"daily": {"temperature_2m_max,temperature_2m_min"},
			},
		},
		{
			name: "JSON overrides flags and preserves omitted fields",
			args: []string{"--lat", "12", "--lon", "34", "--forecast-days", "3",
				"--current", "rain,snowfall", "--timezone", "Europe/Berlin",
				"latitude:0", "forecast_days:0", "current:[]"},
			want: url.Values{
				"latitude": {"0"}, "longitude": {"34"}, "forecast_days": {"0"},
				"current": nil, "timezone": {"Europe/Berlin"},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			want := url.Values{
				"latitude": {"52.366"}, "longitude": {"4.901"}, "current": {"temperature_2m,precipitation"},
				"timezone": {"auto"}, "forecast_days": {"7"}, "past_days": {"0"},
			}
			for name, value := range tt.want {
				if value == nil {
					delete(want, name)
				} else {
					want[name] = value
				}
			}
			calls := 0
			const body = `{"current":{"temperature_2m":12.3}}`
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodGet || r.URL.Scheme != "https" ||
					r.URL.Host != "api.open-meteo.com" || r.URL.Path != "/v1/forecast" {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
					t.Errorf("query = %v, want %v", got, want)
				}
				if got := r.Header.Get("Accept"); got != "application/json" {
					t.Errorf("Accept = %q, want application/json", got)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			var output bytes.Buffer
			command := newCommand(client)
			command.Writer = &output
			command.ErrWriter = io.Discard
			if err := command.Run(t.Context(), append([]string{"open-meteo"}, tt.args...)); err != nil {
				t.Fatal(err)
			}
			var got map[string]map[string]float64
			if err := jsonr.Unmarshal(output.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			wantResponse := map[string]map[string]float64{"current": {"temperature_2m": 12.3}}
			if calls != 1 || !reflect.DeepEqual(got, wantResponse) {
				t.Fatalf("requests = %d, output = %q", calls, output.String())
			}
		})
	}
}

func TestWeatherVariableCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "fish", "zsh"} {
		for _, tt := range []struct {
			name  string
			words []string
			want  []string
		}{
			{"current", []string{"--current", "wind_"}, []string{"wind_direction_10m", "wind_gusts_10m", "wind_speed_10m"}},
			{"hourly", []string{"--hourly", "soil_temperature_"}, []string{"soil_temperature_0cm", "soil_temperature_18cm", "soil_temperature_54cm", "soil_temperature_6cm"}},
			{"daily", []string{"--daily", "temperature_2m_"}, []string{"temperature_2m_max", "temperature_2m_mean", "temperature_2m_min"}},
			{"current excludes hourly", []string{"--current", "soil_"}, nil},
			{"hourly excludes daily", []string{"--hourly", "sunrise"}, nil},
			{"daily excludes current", []string{"--daily", "is_day"}, nil},
			{"unknown", []string{"--hourly", "unknown"}, nil},
			{"repeated flag", []string{"--hourly", "rain", "--hourly", "snow"}, []string{"snow_depth", "snowfall"}},
			{"comma separated", []string{"--current", "temperature_2m,wind_speed_"}, []string{"temperature_2m,wind_speed_10m", "temperature_2m,wind_speed_10m,"}},
			{"multiple commas", []string{"--hourly", "rain,snowfall,weather_"}, []string{"rain,snowfall,weather_code", "rain,snowfall,weather_code,"}},
			{"inline flag", []string{"--daily=temperature_2m_max,sunrise"}, []string{"temperature_2m_max,sunrise", "temperature_2m_max,sunrise,"}},
		} {
			t.Run(shell+"/"+tt.name, func(t *testing.T) {
				completion := cli.MakeCompletion(t.Context(), newCommand(nil), shell, tt.words, nil)
				var got []string
				for _, suggestion := range completion.Output {
					got = append(got, suggestion.Text)
					if suggestion.Note == "" && !strings.HasSuffix(suggestion.Text, ",") {
						t.Errorf("suggestion %q has no description", suggestion.Text)
					}
				}
				if !slices.Equal(got, tt.want) {
					t.Fatalf("completion of %q = %q, want %q", tt.words, got, tt.want)
				}
			})
		}
	}
}

func TestRequestErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{name: "API error", want: `400 Bad Request: {"error":true,"reason":"invalid variable"}`},
		{name: "invalid JSON", args: []string{"hourly:["}, want: "invalid relaxed JSON"},
		{name: "unknown field", args: []string{"forecats_days:2"}, want: "forecats_days"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Status:     "400 Bad Request",
					Body:       io.NopCloser(strings.NewReader(`{"error":true,"reason":"invalid variable"}`)),
				}, nil
			})}
			var output bytes.Buffer
			command := newCommand(client)
			command.Writer = &output
			command.ErrWriter = io.Discard
			err := command.Run(t.Context(), append([]string{"open-meteo"}, tt.args...))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			wantCalls := 0
			if len(tt.args) == 0 {
				wantCalls = 1
			}
			if calls != wantCalls || output.Len() != 0 {
				t.Fatalf("requests = %d, want %d; stdout = %q", calls, wantCalls, output.String())
			}
		})
	}
}
