# Open-Meteo CLI example

Request forecasts from the [Open-Meteo Forecast API](https://open-meteo.com/en/docs)
without an API key. Run these commands from `examples/open-meteo`.
The response is written as JSON to stdout; errors go to stderr.

Install the command and shell completion:

```sh
go install .
open-meteo completion --install
```

Ensure Go's binary directory (`GOBIN`, or `$(go env GOPATH)/bin` by default) is
on your `PATH`. Completion installation selects the shell from `$SHELL`;
pass `bash`, `fish`, or `zsh` explicitly to choose another shell.

```sh
# Current temperature and precipitation in Amsterdam (the defaults).
open-meteo

# Set commonly used parameters with flags.
open-meteo --latitude 51.5072 --longitude -0.1276 \
  --current temperature_2m,wind_speed_10m --forecast-days 3

# Every field of ForecastRequest is available as relaxed JSON arguments.
open-meteo latitude:40.7128 longitude:-74.0060 \
  hourly:[temperature_2m precipitation_probability] \
  temperature_unit:fahrenheit wind_speed_unit:mph

# Standard JSON works too.
open-meteo '{"latitude":35.6762,"longitude":139.6503,"daily":["temperature_2m_max","temperature_2m_min"]}'

# Combine flags and JSON. JSON fields override flags, so this requests 2 days.
open-meteo --forecast-days 7 forecast_days:2 \
  'daily:[temperature_2m_max temperature_2m_min]' timezone:Europe/Berlin
```

`ForecastRequest` in [open-meteo.go](open-meteo.go) defines the supported parameters.
Its `json` tags match API query names, and its `help` tags describe fields during
completion. The `Before` hook copies the parsed flags into
`JSONArguments[ForecastRequest].Value`, then JSON arguments update those defaults.
Omitted fields retain their values; explicit zeroes and empty arrays are accepted.
The request converts arrays to comma-separated query values and URL-escapes them.
Open-Meteo validates parameter values and combinations.

The `--current`, `--hourly`, and `--daily` flags accept comma-separated values or
repeated occurrences. Quote JSON arrays and objects to protect them from shell
expansion. Run `open-meteo --help` to list the flags.

Completion suggests flags and all request fields, including fields available only
through JSON arguments, such as `temperature_unit`, `past_days`, and `start_date`.
The `--current`, `--hourly`, and `--daily` flags suggest weather variable names
with descriptions from [variables.go](variables.go), including after a comma in
a list such as `--hourly temperature_2m,wind_`.
