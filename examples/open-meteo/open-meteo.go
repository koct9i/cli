//nolint:goconst //ok
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/koct9i/cli"
	"github.com/koct9i/cli/humanize"
	"github.com/koct9i/cli/jsonr"
)

const (
	openMeteoEndpoint = "https://api.open-meteo.com/v1/forecast"
)

// Weather variable names and descriptions from https://open-meteo.com/en/docs.
var currentWeatherVariables = []cli.Suggestion{
	{Text: "temperature_2m", Note: "Temperature (2 m)"},
	{Text: "relative_humidity_2m", Note: "Relative Humidity (2 m)"},
	{Text: "apparent_temperature", Note: "Apparent Temperature"},
	{Text: "is_day", Note: "Is Day or Night"},
	{Text: "precipitation", Note: "Precipitation (rain + showers + snow)"},
	{Text: "rain", Note: "Rain"},
	{Text: "showers", Note: "Showers"},
	{Text: "snowfall", Note: "Snowfall"},
	{Text: "weather_code", Note: "Weather code"},
	{Text: "cloud_cover", Note: "Cloud Cover Total"},
	{Text: "pressure_msl", Note: "Sea Level Pressure"},
	{Text: "surface_pressure", Note: "Surface Pressure"},
	{Text: "wind_speed_10m", Note: "Wind Speed (10 m)"},
	{Text: "wind_direction_10m", Note: "Wind Direction (10 m)"},
	{Text: "wind_gusts_10m", Note: "Wind Gusts (10 m)"},
}

var hourlyWeatherVariables = []cli.Suggestion{
	{Text: "temperature_2m", Note: "Temperature (2 m)"},
	{Text: "relative_humidity_2m", Note: "Relative Humidity (2 m)"},
	{Text: "dew_point_2m", Note: "Dewpoint (2 m)"},
	{Text: "apparent_temperature", Note: "Apparent Temperature"},
	{Text: "precipitation_probability", Note: "Precipitation Probability"},
	{Text: "precipitation", Note: "Precipitation (rain + showers + snow)"},
	{Text: "rain", Note: "Rain"},
	{Text: "showers", Note: "Showers"},
	{Text: "snowfall", Note: "Snowfall"},
	{Text: "snow_depth", Note: "Snow Depth"},
	{Text: "weather_code", Note: "Weather code"},
	{Text: "pressure_msl", Note: "Sea Level Pressure"},
	{Text: "surface_pressure", Note: "Surface Pressure"},
	{Text: "cloud_cover", Note: "Cloud Cover Total"},
	{Text: "cloud_cover_low", Note: "Cloud Cover Low"},
	{Text: "cloud_cover_mid", Note: "Cloud Cover Mid"},
	{Text: "cloud_cover_high", Note: "Cloud Cover High"},
	{Text: "visibility", Note: "Visibility"},
	{Text: "evapotranspiration", Note: "Evapotranspiration"},
	{Text: "et0_fao_evapotranspiration", Note: "Reference Evapotranspiration (ET₀)"},
	{Text: "vapour_pressure_deficit", Note: "Vapour Pressure Deficit"},
	{Text: "wind_speed_10m", Note: "Wind Speed (10 m)"},
	{Text: "wind_speed_80m", Note: "Wind Speed (80 m)"},
	{Text: "wind_speed_120m", Note: "Wind Speed (120 m)"},
	{Text: "wind_speed_180m", Note: "Wind Speed (180 m)"},
	{Text: "wind_direction_10m", Note: "Wind Direction (10 m)"},
	{Text: "wind_direction_80m", Note: "Wind Direction (80 m)"},
	{Text: "wind_direction_120m", Note: "Wind Direction (120 m)"},
	{Text: "wind_direction_180m", Note: "Wind Direction (180 m)"},
	{Text: "wind_gusts_10m", Note: "Wind Gusts (10 m)"},
	{Text: "temperature_80m", Note: "Temperature (80 m)"},
	{Text: "temperature_120m", Note: "Temperature (120 m)"},
	{Text: "temperature_180m", Note: "Temperature (180 m)"},
	{Text: "soil_temperature_0cm", Note: "Soil Temperature (0 cm)"},
	{Text: "soil_temperature_6cm", Note: "Soil Temperature (6 cm)"},
	{Text: "soil_temperature_18cm", Note: "Soil Temperature (18 cm)"},
	{Text: "soil_temperature_54cm", Note: "Soil Temperature (54 cm)"},
	{Text: "soil_moisture_0_to_1cm", Note: "Soil Moisture (0-1 cm)"},
	{Text: "soil_moisture_1_to_3cm", Note: "Soil Moisture (1-3 cm)"},
	{Text: "soil_moisture_3_to_9cm", Note: "Soil Moisture (3-9 cm)"},
	{Text: "soil_moisture_9_to_27cm", Note: "Soil Moisture (9-27 cm)"},
	{Text: "soil_moisture_27_to_81cm", Note: "Soil Moisture (27-81 cm)"},
	{Text: "uv_index", Note: "UV Index"},
	{Text: "uv_index_clear_sky", Note: "UV Index Clear Sky"},
	{Text: "is_day", Note: "Is Day or Night"},
	{Text: "sunshine_duration", Note: "Sunshine Duration"},
	{Text: "wet_bulb_temperature_2m", Note: "Wet Bulb Temperature (2 m)"},
	{Text: "total_column_integrated_water_vapour", Note: "Total Column Integrated Water Vapour"},
	{Text: "cape", Note: "CAPE"},
	{Text: "lifted_index", Note: "Lifted Index"},
	{Text: "convective_inhibition", Note: "Convective Inhibition"},
	{Text: "freezing_level_height", Note: "Freezing Level Height"},
	{Text: "boundary_layer_height", Note: "Boundary Layer Height PBL"},
	{Text: "shortwave_radiation", Note: "Shortwave Solar Radiation GHI"},
	{Text: "direct_radiation", Note: "Direct Solar Radiation"},
	{Text: "diffuse_radiation", Note: "Diffuse Solar Radiation DHI"},
	{Text: "direct_normal_irradiance", Note: "Direct Normal Irradiance DNI"},
	{Text: "global_tilted_irradiance", Note: "Global Tilted Radiation GTI"},
	{Text: "terrestrial_radiation", Note: "Terrestrial Solar Radiation"},
	{Text: "shortwave_radiation_instant", Note: "Shortwave Solar Radiation GHI (Instant)"},
	{Text: "direct_radiation_instant", Note: "Direct Solar Radiation (Instant)"},
	{Text: "diffuse_radiation_instant", Note: "Diffuse Solar Radiation DHI (Instant)"},
	{Text: "direct_normal_irradiance_instant", Note: "Direct Normal Irradiance DNI (Instant)"},
	{Text: "global_tilted_irradiance_instant", Note: "Global Tilted Radiation GTI (Instant)"},
	{Text: "terrestrial_radiation_instant", Note: "Terrestrial Solar Radiation (Instant)"},
}

var dailyWeatherVariables = []cli.Suggestion{
	{Text: "weather_code", Note: "Weather code"},
	{Text: "temperature_2m_max", Note: "Maximum Temperature (2 m)"},
	{Text: "temperature_2m_min", Note: "Minimum Temperature (2 m)"},
	{Text: "apparent_temperature_max", Note: "Maximum Apparent Temperature (2 m)"},
	{Text: "apparent_temperature_min", Note: "Minimum Apparent Temperature (2 m)"},
	{Text: "uv_index_max", Note: "UV Index"},
	{Text: "uv_index_clear_sky_max", Note: "UV Index Clear Sky"},
	{Text: "sunrise", Note: "Sunrise"},
	{Text: "sunset", Note: "Sunset"},
	{Text: "daylight_duration", Note: "Daylight Duration"},
	{Text: "sunshine_duration", Note: "Sunshine Duration"},
	{Text: "moonrise", Note: "Moonrise"},
	{Text: "moonset", Note: "Moonset"},
	{Text: "moon_phase", Note: "Moon Phase"},
	{Text: "rain_sum", Note: "Rain Sum"},
	{Text: "showers_sum", Note: "Showers Sum"},
	{Text: "snowfall_sum", Note: "Snowfall Sum"},
	{Text: "precipitation_sum", Note: "Precipitation Sum"},
	{Text: "precipitation_hours", Note: "Precipitation Hours"},
	{Text: "precipitation_probability_max", Note: "Precipitation Probability Max"},
	{Text: "wind_speed_10m_max", Note: "Maximum Wind Speed (10 m)"},
	{Text: "wind_gusts_10m_max", Note: "Maximum Wind Gusts (10 m)"},
	{Text: "wind_direction_10m_dominant", Note: "Dominant Wind Direction (10 m)"},
	{Text: "shortwave_radiation_sum", Note: "Shortwave Radiation Sum"},
	{Text: "et0_fao_evapotranspiration", Note: "Reference Evapotranspiration (ET₀)"},
	{Text: "temperature_2m_mean", Note: "Mean Temperature (2 m)"},
	{Text: "apparent_temperature_mean", Note: "Mean Apparent Temperature (2 m)"},
	{Text: "cape_mean", Note: "Mean CAPE"},
	{Text: "cape_max", Note: "Maximum CAPE"},
	{Text: "cape_min", Note: "Minimum CAPE"},
	{Text: "cloud_cover_mean", Note: "Mean Cloud Cover"},
	{Text: "cloud_cover_max", Note: "Maximum Cloud Cover"},
	{Text: "cloud_cover_min", Note: "Minimum Cloud Cover"},
	{Text: "dew_point_2m_mean", Note: "Mean Dewpoint (2 m)"},
	{Text: "dew_point_2m_max", Note: "Maximum Dewpoint (2 m)"},
	{Text: "dew_point_2m_min", Note: "Minimum Dewpoint (2 m)"},
	{Text: "et0_fao_evapotranspiration_sum", Note: "Reference Evapotranspiration Sum (ET₀)"},
	{Text: "growing_degree_days_base_0_limit_50", Note: "Growing Degree Days Base 0 Limit 50"},
	{Text: "leaf_wetness_probability_mean", Note: "Mean Leaf Wetness Probability"},
	{Text: "precipitation_probability_mean", Note: "Mean Precipitation Probability"},
	{Text: "precipitation_probability_min", Note: "Minimum Precipitation Probability"},
	{Text: "relative_humidity_2m_mean", Note: "Mean Relative Humidity (2 m)"},
	{Text: "relative_humidity_2m_max", Note: "Maximum Relative Humidity (2 m)"},
	{Text: "relative_humidity_2m_min", Note: "Minimum Relative Humidity (2 m)"},
	{Text: "snowfall_water_equivalent_sum", Note: "Snowfall Water Equivalent Sum"},
	{Text: "pressure_msl_mean", Note: "Mean Sea Level Pressure"},
	{Text: "pressure_msl_max", Note: "Maximum Sea Level Pressure"},
	{Text: "pressure_msl_min", Note: "Minimum Sea Level Pressure"},
	{Text: "surface_pressure_mean", Note: "Mean Surface Pressure"},
	{Text: "surface_pressure_max", Note: "Maximum Surface Pressure"},
	{Text: "surface_pressure_min", Note: "Minimum Surface Pressure"},
	{Text: "updraft_max", Note: "Maximum Updraft"},
	{Text: "visibility_mean", Note: "Mean Visibility"},
	{Text: "visibility_min", Note: "Minimum Visibility"},
	{Text: "visibility_max", Note: "Maximum Visibility"},
	{Text: "wind_gusts_10m_mean", Note: "Mean Wind Gusts (10 m)"},
	{Text: "wind_speed_10m_mean", Note: "Mean Wind Speed (10 m)"},
	{Text: "wind_gusts_10m_min", Note: "Minimum Wind Gusts (10 m)"},
	{Text: "wind_speed_10m_min", Note: "Minimum Wind Speed (10 m)"},
	{Text: "wet_bulb_temperature_2m_mean", Note: "Mean Wet Bulb Temperature (2 m)"},
	{Text: "wet_bulb_temperature_2m_max", Note: "Maximum Wet Bulb Temperature (2 m)"},
	{Text: "wet_bulb_temperature_2m_min", Note: "Minimum Wet Bulb Temperature (2 m)"},
	{Text: "vapour_pressure_deficit_max", Note: "Maximum Vapour Pressure Deficit"},
}

// ForecastRequest contains parameters for https://open-meteo.com/en/docs.
// JSON and help tags also describe the fields to shell completion.
type ForecastRequest struct {
	Latitude          float64  `json:"latitude" help:"Latitude in degrees (-90 to 90)"`
	Longitude         float64  `json:"longitude" help:"Longitude in degrees (-180 to 180)"`
	Current           []string `json:"current,omitempty" help:"Current weather variables, such as temperature_2m"`
	Hourly            []string `json:"hourly,omitempty" help:"Hourly weather variables, such as precipitation_probability"`
	Daily             []string `json:"daily,omitempty" help:"Daily weather variables, such as temperature_2m_max"`
	TemperatureUnit   string   `json:"temperature_unit,omitempty" help:"Temperature unit: celsius or fahrenheit"`
	WindSpeedUnit     string   `json:"wind_speed_unit,omitempty" help:"Wind speed unit: kmh, ms, mph, or kn"`
	PrecipitationUnit string   `json:"precipitation_unit,omitempty" help:"Precipitation unit: mm or inch"`
	Timezone          string   `json:"timezone,omitempty" help:"Timezone: auto, GMT, or an IANA timezone name"`
	ForecastDays      int      `json:"forecast_days" help:"Number of forecast days (0 to 16)"`
	PastDays          int      `json:"past_days" help:"Number of past days (0 to 92)"`
	StartDate         string   `json:"start_date,omitempty" help:"First date to request (YYYY-MM-DD)"`
	EndDate           string   `json:"end_date,omitempty" help:"Last date to request (YYYY-MM-DD)"`
}

func (r ForecastRequest) query() url.Values {
	values := url.Values{
		"latitude":           {strconv.FormatFloat(r.Latitude, 'f', -1, 64)},
		"longitude":          {strconv.FormatFloat(r.Longitude, 'f', -1, 64)},
		"current":            {strings.Join(r.Current, ",")},
		"hourly":             {strings.Join(r.Hourly, ",")},
		"daily":              {strings.Join(r.Daily, ",")},
		"temperature_unit":   {r.TemperatureUnit},
		"wind_speed_unit":    {r.WindSpeedUnit},
		"precipitation_unit": {r.PrecipitationUnit},
		"timezone":           {r.Timezone},
		"forecast_days":      {strconv.Itoa(r.ForecastDays)},
		"past_days":          {strconv.Itoa(r.PastDays)},
		"start_date":         {r.StartDate},
		"end_date":           {r.EndDate},
	}
	for name, value := range values {
		if value[0] == "" {
			values.Del(name)
		}
	}
	return values
}

func (r ForecastRequest) execute(ctx context.Context, client *http.Client) (any, error) {
	url := openMeteoEndpoint + "?" + r.query().Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request Open-Meteo forecast: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, err := io.ReadAll(io.LimitReader(response.Body, 4096))
		if err != nil {
			return nil, fmt.Errorf("Open-Meteo: %s: %w", response.Status, err)
		}
		return nil, fmt.Errorf("Open-Meteo: %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	var res any
	err = json.UnmarshalRead(response.Body, &res)
	return res, err
}

func newCommand(client *http.Client) *cli.Command {
	request := ForecastRequest{
		Latitude:     52.366,
		Longitude:    4.901,
		Current:      []string{"temperature_2m", "precipitation"},
		Timezone:     "auto",
		ForecastDays: 7,
	}

	arguments := &cli.JSONArguments[ForecastRequest]{
		Name:        "request",
		Destination: &request,
		UsageText:   "[request JSON ...]",
	}

	var stdJSON bool

	command := cli.Command{
		Name:      "open-meteo",
		Usage:     "Request weather forecasts from Open-Meteo",
		ArgsUsage: "[request JSON ...]",
		Description: "Defaults to the current temperature and precipitation in Amsterdam. Pass request fields as relaxed JSON.\n" +
			"JSON fields override flags; omitted fields keep their flag values or defaults.",
		HideHelp: true,
		Flags: []cli.Flag{
			&cli.HelpFlag,
			&cli.Float64Flag{
				Name:        "latitude",
				Aliases:     []string{"lat"},
				Usage:       "Latitude in degrees",
				Value:       request.Latitude,
				Destination: &request.Latitude,
				Local:       true,
			},
			&cli.Float64Flag{
				Name:        "longitude",
				Aliases:     []string{"lon"},
				Usage:       "Longitude in degrees",
				Value:       request.Longitude,
				Destination: &request.Longitude,
				Local:       true,
			},
			&cli.StringSliceFlag{
				Name:        "current",
				Usage:       "Current weather variables (comma-separated or repeated)",
				Value:       request.Current,
				Destination: &request.Current,
				Suggestions: currentWeatherVariables,
				Local:       true,
			},
			&cli.StringSliceFlag{
				Name:        "hourly",
				Usage:       "Hourly weather variables (comma-separated or repeated)",
				Destination: &request.Hourly,
				Suggestions: hourlyWeatherVariables,
				Local:       true,
			},
			&cli.StringSliceFlag{
				Name:        "daily",
				Usage:       "Daily weather variables (comma-separated or repeated)",
				Destination: &request.Daily,
				Suggestions: dailyWeatherVariables,
				Local:       true,
			},
			&cli.StringFlag{
				Name:        "timezone",
				Usage:       "Timezone name, auto, or GMT",
				Value:       request.Timezone,
				Destination: &request.Timezone,
				Local:       true,
			},
			&cli.IntFlag{
				Name:        "forecast-days",
				Usage:       "Number of forecast days (0 to 16)",
				Value:       request.ForecastDays,
				Destination: &request.ForecastDays,
				Local:       true,
			},
			&cli.BoolFlag{
				Name:        "json",
				Usage:       "Print standard JSON",
				Destination: &stdJSON,
				Local:       true,
			},
		},
		Arguments: []cli.Argument{arguments},
		Commands:  []*cli.Command{cli.CompletionCommand()},
		Before: func(ctx context.Context, _ *cli.Command) (context.Context, error) {
			// Flags have been parsed; use them as the base for the JSON arguments.
			arguments.Value = request
			return ctx, nil
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			response, err := request.execute(ctx, client)
			if err != nil {
				return err
			}
			if stdJSON {
				return json.MarshalWrite(c.Writer, response, json.Deterministic(true), jsontext.WithIndent("  "))
			}
			return jsonr.NewEncoder(c.Writer, humanize.JSONOptions).Encode(response)
		},
	}
	return &command
}

func main() {
	command := newCommand(&http.Client{Timeout: 30 * time.Second})
	if err := command.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
