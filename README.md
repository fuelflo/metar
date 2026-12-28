# metar

[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/Linux%20%7C%20macOS%20%7C%20Windows-amd64%20%2B%20arm64-blue)](.github/workflows/build.yml)
[![Weather](https://img.shields.io/badge/weather-NOAA-005EA8)](https://aviationweather.gov/)

Check airport observations (METAR) and forecasts (TAF) from your terminal. One executable, no account or API key.

**[Download the latest release](https://github.com/fuelflo/metar/releases/latest)** · [Install](#install) · [Departure and arrival](#departure-and-arrival) · [Options](#options) · [Changelog](changelog.md)

```sh
metar MUC                       # Recent observations and forecast
metar -c -a MUC FRA BER         # Compare current conditions and report ages
metar -f -e 0930,1645 MUC JFK   # Highlight two times in both forecasts
metar -s "new york"             # Find airport codes offline
```

## Weather colors

Strong gusts and a small temperature–dew point spread stand out in red. Remarks (`RMK`) stay gray. The screenshots use sample reports; colors depend on your terminal theme.

![JFK METAR and TAF with red 35-knot gusts, red 07/06 temperature and dew point, yellow 25-knot gusts and gray remarks](docs/terminal-warnings.png)

## Compact view

Use `-c` for one row per station. Add `-a` to see how old each observation is.

![Six-airport comparison with observation times, wind, visibility, clouds, temperature and dew point, pressure and age](docs/terminal-compact.png)

## Departure and arrival

```sh
metar -e 1430 LHR
metar -f -e 0930,1645 MUC JFK
```

`-e 1430` highlights forecast groups that overlap **13:30–15:30 UTC** with a light blue-gray background. Separate multiple times with commas. Every time applies to every airport.

![Munich TAF with prevailing and temporary forecast groups highlighted for 09:30 and 16:45 UTC](docs/terminal-eta.png)

Use `HHMM` or `HH:MM`, optionally followed by `Z`. Each time means its next occurrence within 24 hours. Earlier clock times mean tomorrow. Watch mode keeps those dates fixed.

The background marks entire groups. During `BECMG`, both the previous and incoming conditions may apply. `TEMPO` and `PROB` apply only during their stated periods. Read the full forecast for conditions carried over from earlier groups. A time window outside the forecast has no highlight.

Use normal output or `-f` in a color terminal. If highlights are missing, check `NO_COLOR`, `TERM` and whether output is redirected.

## Install

Download one executable and `SHA256SUMS` from [Releases](https://github.com/fuelflo/metar/releases). Choose `amd64` for Intel/AMD x64 or `arm64` for Apple Silicon and other ARM64 systems. macOS builds use `darwin` in the filename. Run the appropriate commands in the download directory and verify the checksum before installing.

**Linux (x64)**

```sh
sha256sum --ignore-missing -c SHA256SUMS
mkdir -p "$HOME/.local/bin"
install -m 755 metar-*-linux-amd64 "$HOME/.local/bin/metar"
```

**macOS (Apple Silicon)**

```sh
grep 'darwin-arm64$' SHA256SUMS | shasum -a 256 -c -
mkdir -p "$HOME/.local/bin"
install -m 755 metar-*-darwin-arm64 "$HOME/.local/bin/metar"
```

No `sudo` needed. This replaces an existing `~/.local/bin/metar`. If `metar -V` gives “command not found”, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.bashrc` or `~/.zshrc` and open a new terminal.

**Windows (PowerShell, x64)**

Compare the hash with the matching entry in `SHA256SUMS` before renaming the file.

```powershell
Get-FileHash .\metar-*-windows-amd64.exe -Algorithm SHA256
Get-Content .\SHA256SUMS
Rename-Item .\metar-*-windows-amd64.exe metar.exe
.\metar.exe -h
```

## Options

`metar [options] STATION ...` accepts IATA and ICAO codes in any case. Put options first. `MUC`, `muc` and `EDDM` resolve to the same airport and are queried once. By default, each station shows up to four observations from the last four hours, newest first, and one forecast.

Normal and compact output split multiple stations into two batches. After 250 ms, a temporary terminal message lists pending stations. If the second batch arrives first, metar waits up to 300 ms for the first to preserve input order. After that it prints the ready batch. Use `--no-stream` for guaranteed order. Raw and JSON output keep input order by default and omit the waiting message.

| Option | What it does |
|---|---|
| `-c` | Latest observation per station in a table; overrides `-n` |
| `-a` | Show observation age in minutes, including in the table |
| `-e TIME,...` or `--eta` | Highlight TAF groups within ±1 hour of each UTC time |
| `-m` / `-f` | Only observations / only forecasts |
| `-n N` | Up to 1–70 observations per station. `1` requests only the latest; higher values search `N + 2` hours, capped at 36 hours |
| `-w N` | Refresh after 60–86400 seconds; `0` runs once. Stop with Ctrl+C |
| `-t N` | Request timeout in seconds (1–60, default 10) |
| `--stream` | Stream two batches (default for normal and compact output, optional with `-r`, unavailable with `-j`) |
| `--no-stream` | Fetch all stations together and preserve input order |
| `-r` / `-j` | Raw messages / JSON array |
| `--no-color` | Disable colors, as does setting `NO_COLOR` |
| `--no-cache` | Bypass the local weather cache |
| `-s TEXT` | Search for an airport by name or code |
| `-lc [TEXT]` / `-la CODE ...` | List countries and ISO codes / list stations by country |
| `--update-stations` | Update the local station directory now; use alone |
| `--no-update` | Skip the automatic station directory update |
| `-v` | Print version, platform, cache or network timings to stderr |
| `-V` / `-h` | Show version / help |

Choose one of `-c`, `-r`, `-j`. Use `-a` with normal or compact observations. Some stations have no TAF; use `-m` for these. Reporting frequency and service limits can reduce the number of observations returned.

## Reading the output

| Group | Normal | Yellow | Red |
|---|---|---|---|
| Strongest wind or gust | Blue below 20 kt | 20 to under 30 kt | 30 kt or higher |
| Temperature minus dew point | Plain above 2°C | Above 1°C through 2°C | 1°C or less |

Colors are visual cues, not operational limits. Forecast changes are magenta, `CAVOK` green, thunderstorms and heavy precipitation red, and remarks gray. `WC` means wind chill, `HI` heat index and `RH` estimated relative humidity. Values appear when applicable and the necessary measurements are available.

<details>
<summary>Compact table and units</summary>

Times are UTC. Wind retains its reported unit. Visibility is in metres or statute miles (`SM`); `9999` means at least 10 km. The table shows `CAVOK` with `9999` and only the first cloud layer or sky condition. `T/TD` is temperature/dew point in °C; `M` means below zero. Pressure is in hPa unless shown as an `A` group (`A2992` = 29.92 inHg). A dash means missing or unrecognized data.

</details>

## Refreshing data

```sh
metar -c -a -w 300 MUC FRA BER   # Refresh weather every five minutes
metar --no-cache -v DEL PVG BGGH # Check live request timings
metar --update-stations          # Refresh airport names and codes
```

**Weather:** Matching batches can share a cached response for up to 60 seconds, even if you reorder stations within a batch. Expired data needs server confirmation or a new download. `-v` shows response age; `-a` shows observation age. Both cache checks start immediately. When both batches need a download, the second starts after 650 ms unless an early rejection or cooldown prevents it. Streaming can show results sooner but may increase total time.

**Station directory:** Searches work offline. Weather queries refresh the directory after 90 days. On failure, the last valid copy stays in use and automatic retries wait seven days. In your system's user cache, delete `metar/stations.json` to restore the bundled directory or `metar/weather/` to clear weather responses.

## Scripts

```sh
metar -r -m -n 1 EDDM >> weather.log
metar -j -m -n 1 MUC FRA
```

Raw output preserves messages. JSON returns an array of stations with `icaoId`, optional `metars` and optional `rawTaf`. Observations include `obsTime` (Unix seconds), `temp`, `dewp`, `wspd` (knots) and `rawOb`. Missing measurements are `null`.

Watch mode emits one JSON line per successful refresh, honors longer `Retry-After` delays and stops on HTTP 400, 403 or 404. Diagnostics go to stderr. Exit codes: **0** success, **1** failed or incomplete results, **2** invalid arguments.

## Build from source

Run from the project root with Go 1.26 or newer. No external Go modules are required.

```sh
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags='-s -w' -o metar .
./metar -V
```

Omit `-ldflags='-s -w'` for debugging. See [station maintenance](util/README.md) and the [build workflow](.github/workflows/build.yml).

## Credits

Fork of [esperlu/metar](https://github.com/esperlu/metar) by Jean-Luc Lacroix. [MIT license](LICENSE). Weather: [NOAA Aviation Weather Center](https://aviationweather.gov/data/api/). Station data: [OurAirports](https://ourairports.com/data/) and AviationWeather.gov.

AI tools assisted with development, testing and documentation of this fork.
