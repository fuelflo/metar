<div align="center">

# metar

**Airport weather (METAR and TAF) in your terminal.**<br>
One executable, no account, no API key.

[![Build](https://github.com/fuelflo/metar/actions/workflows/build.yml/badge.svg?branch=master&event=push)](https://github.com/fuelflo/metar/actions/workflows/build.yml)
[![Release](https://img.shields.io/github/v/release/fuelflo/metar)](https://github.com/fuelflo/metar/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/Linux%20%7C%20macOS%20%7C%20Windows-amd64%20%2B%20arm64-blue)](https://github.com/fuelflo/metar/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

[Install](#install) · [Usage](#usage) · [Options](#options) · [Changelog](changelog.md)

</div>

![JFK METAR and TAF with strong gusts and a small temperature–dew point spread in red and yellow, remarks in gray](docs/terminal-warnings.png)

## Usage

```sh
metar MUC                       # Recent observations and forecast
metar -c -a MUC FRA BER         # Compare current conditions and report ages
metar -f -e 0930,1645 MUC JFK   # Highlight two UTC times in both forecasts
metar -s "new york"             # Find airport codes offline
```

Use IATA (`MUC`) or ICAO (`EDDM`) codes, and put options before them.

### Compare airports

`-c` shows one row per station. `-a` adds the age of each observation.

![Six-airport comparison with observation times, wind, visibility, clouds, temperature and dew point, pressure and age](docs/terminal-compact.png)

### Departure and arrival

`-e 1430` highlights forecast groups that overlap **13:30–15:30 UTC**.

![Munich TAF with forecast groups highlighted for 09:30 and 16:45 UTC](docs/terminal-eta.png)

Times are `HHMM` or `HH:MM` and mean their next occurrence within 24 hours. Whole groups are highlighted, so read the full forecast for conditions carried over from earlier ones.

## Install

With Go 1.26 or newer:

```sh
go install github.com/fuelflo/metar/v2@latest
```

This installs to `$(go env GOPATH)/bin`, so add that folder to your `PATH`.

**Or download a binary.** Get your file and `SHA256SUMS` from the [latest release](https://github.com/fuelflo/metar/releases/latest). Choose `amd64` for Intel/AMD or `arm64` for ARM, including Apple Silicon. macOS files are named `darwin`.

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

If `metar` is not found, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.bashrc` or `~/.zshrc` and open a new terminal.

**Windows (PowerShell, x64)**

Check that the hash matches the entry in `SHA256SUMS`, then rename the file.

```powershell
Get-FileHash .\metar-*-windows-amd64.exe -Algorithm SHA256
Get-Content .\SHA256SUMS
Rename-Item .\metar-*-windows-amd64.exe metar.exe
.\metar.exe -h
```

## Options

| Option | What it does |
|---|---|
| `-c` | Latest observation per station in a table |
| `-a` | Show observation age in minutes |
| `-e TIME,...`, `--eta` | Highlight forecast groups within ±1 hour of each UTC time |
| `-m` / `-f` | Only observations / only forecasts |
| `-n N` | Up to N observations per station (1–70, default 4) |
| `-w N` | Refresh every 60–86400 seconds, `0` runs once |
| `-r` / `-j` | Raw messages / JSON |
| `-s TEXT` | Search for an airport by name or code |
| `--no-color` | Disable colors (or set `NO_COLOR`) |
| `-h` / `-V` | Help / version |

<details>
<summary><b>More options</b></summary>

| Option | What it does |
|---|---|
| `-t N` | Request timeout in seconds (1–60, default 10) |
| `--stream` / `--no-stream` | Print stations in two batches as they arrive / fetch all together in input order |
| `--no-cache` | Bypass the weather cache |
| `-lc [TEXT]` / `-la CODE ...` | List countries / list stations by country |
| `--update-stations` | Update the station directory now (use alone) |
| `--no-update` | Skip the automatic station update |
| `-v` | Print diagnostics and network timings to stderr |

Choose only one of `-c`, `-r` and `-j`. Some stations have no TAF, so use `-m` for these.

</details>

<details>
<summary><b>Colors and units</b></summary>

| Value | Normal | Yellow | Red |
|---|---|---|---|
| Strongest wind or gust | Blue, below 20 kt | 20 to under 30 kt | 30 kt or higher |
| Temperature minus dew point | Plain, above 2°C | Above 1°C through 2°C | 1°C or less |

Colors are visual cues, **not operational limits**. Forecast changes are magenta, `CAVOK` green, thunderstorms and heavy precipitation red, and remarks gray. `WC` is wind chill, `HI` heat index and `RH` estimated relative humidity.

In the compact table, times are UTC and visibility is in metres or statute miles (`SM`). Pressure is in hPa, or inHg for `A` groups (`A2992` = 29.92). `M` means below zero and a dash means no data.

</details>

<details>
<summary><b>Caching and station data</b></summary>

- Weather responses are cached for up to 60 seconds. Use `--no-cache` to skip this.
- Without `--no-stream`, a slow batch may be printed out of input order.
- Airport search works offline. The station directory updates after 90 days during a weather query.
- To reset, delete `metar/stations.json` or `metar/weather/` in your user cache directory.

</details>

<details>
<summary><b>Scripting</b></summary>

```sh
metar -r -m -n 1 EDDM >> weather.log
metar -j -m -n 1 MUC FRA
```

JSON is an array of stations with `icaoId` and optional `metars` and `rawTaf`. Observations include `obsTime` (Unix seconds), `temp`, `dewp`, `wspd` (knots) and `rawOb`. Missing values are `null`.

With `-w`, JSON is one line per refresh. Watch mode stops on HTTP 400, 403 or 404. Exit codes: `0` success, `1` failed or incomplete results, `2` invalid arguments.

</details>

## Build from source

Requires Go 1.26 or newer and no external modules.

```sh
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags='-s -w' -o metar .
```

See also [station maintenance](util/README.md) and the [build workflow](.github/workflows/build.yml).

## Credits and license

Fork of [esperlu/metar](https://github.com/esperlu/metar) by Jean-Luc Lacroix, under the [MIT license](LICENSE). Weather data: [NOAA Aviation Weather Center](https://aviationweather.gov/data/api/). Station data: [OurAirports](https://ourairports.com/data/) and AviationWeather.gov.

> [!NOTE]
> **There is no AI in this program.** It uses no AI models or services. AI tools helped with development, testing and documentation **of this fork only**, not the original project.
