# metar

[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/Linux%20%7C%20macOS%20%7C%20Windows-amd64%20%2B%20arm64-blue)](.github/workflows/build.yml)
[![Weather](https://img.shields.io/badge/weather-NOAA-005EA8)](https://aviationweather.gov/)

**Check airport weather from your terminal.** Enter an airport code like `MUC` or `EDDM` to see recent observations (METAR) and the airport forecast (TAF). One executable, no account or API key. This is a fork of [esperlu/metar](https://github.com/esperlu/metar).

[Download](#download-a-build) · [Install](#install-for-your-user-linux-and-macos) · [Examples](#try-it) · [Update stations](#update-stations) · [All options](#usage) · [Changes](changelog.md)

![Terminal preview: red 35-knot gusts and 1°C spread at JFK, yellow 25-knot gusts and 2°C spread at Munich, and gray RMK remarks](docs/terminal-warnings.png)

Sample reports illustrating the warning colors. Actual colors depend on your terminal theme. Use `--no-color` for plain text.

## Try it

```sh
metar -s munich          # Find an airport code, even offline
metar MUC                # Observations and forecast
metar -f MUC             # Just the forecast
metar -c -a MUC FRA BER  # Compare airports and check observation age
```

For a quick comparison across five airports:

```sh
metar -c -a eddm eddf eddb egll lfpg
```

Example snapshot:

```text
ICAO  TIME   WIND            VIS        CLOUDS     T/TD     QNH   AGE
EDDM  1350Z  26018G28KT      9999       SCT016     08/06    1017   31m
EDDF  1350Z  26014KT         9999       FEW033     11/06    1017   31m
EDDB  1350Z  29016KT         9999       SCT021     09/06    1007   31m
EGLL  1350Z  28013KT         9999       NCD        11/03    1022   31m
LFPG  1400Z  28010KT         9999       SCT036     11/08    1023   21m
```

The table shows the latest observation per station. Time is UTC. Wind and visibility retain their reported units (four digits for metres, `SM` for statute miles). `9999` means at least 10 km. `CAVOK` is shown with `9999`. CLOUDS shows the first reported layer or sky condition. T/TD is temperature/dew point in °C; `M` indicates a negative value. Pressure is in hPa unless the original `A` group is shown (e.g. `A2992` = 29.92 inHg). A dash indicates an absent or unrecognized group. Use the full report for other layers, weather and trends.

## Download a build

1. Open **Releases** in this repository. Under **Assets**, choose `linux`, `darwin` (macOS) or `windows`, then `amd64` (Intel/AMD x64) or `arm64` (Apple Silicon and other ARM64 devices).
2. Download the executable and `SHA256SUMS` into the same directory. If the release offers ZIPs, extract the one for your platform instead.
3. Open a terminal in that directory. Check the file before renaming it. For development builds, sign in to GitHub and look under **Actions → Build metar → successful run → Artifacts**.

**Linux** (example for x64):

```sh
sha256sum --ignore-missing -c SHA256SUMS
mv metar-*-linux-amd64 metar
chmod +x metar
./metar -h
```

**macOS** (example for Apple Silicon):

```sh
grep 'darwin-arm64$' SHA256SUMS | shasum -a 256 -c -
mv metar-*-darwin-arm64 metar
chmod +x metar
./metar -h
```

**Windows PowerShell** (example for x64): compare the printed hash with the one in `SHA256SUMS` before running the file.

```powershell
Get-FileHash .\metar-*-windows-amd64.exe -Algorithm SHA256
Get-Content .\SHA256SUMS
Rename-Item .\metar-*-windows-amd64.exe metar.exe
.\metar.exe -h
```

Use `./metar` (Windows: `.\metar.exe`) in the examples until you put the executable on your `PATH`. Workflow downloads are unsigned and expire after GitHub's retention period.

## Install for your user (Linux and macOS)

After verifying and renaming the download to `metar` as shown above, run these commands from the download directory. No `sudo` is needed. This replaces any previous `metar` in your personal bin directory.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 ./metar "$HOME/.local/bin/metar"
```

If `~/.local/bin` is missing from your `PATH`, add this line once to `~/.bashrc` (Bash) or `~/.zshrc` (Zsh):

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Open a new terminal and run `command -v metar` to check the path, then try `metar -V` and `metar MUC` from any directory.

## Update stations

The app includes an offline directory of airports and weather stations. A weather request checks its age at startup. Once it is 90 days old, the app downloads a fresh copy from OurAirports and AviationWeather.gov. This can delay that request. If the update fails, the last valid directory stays in use and automatic retries wait seven days. Searches never trigger a download.

```sh
metar --update-stations  # Update now and print the local file location
metar --no-update MUC    # Fetch weather without updating the directory
```

Updates are stored in your operating system's user cache under `metar/stations.json`. No rebuild is needed. Deleting that file restores the bundled directory. This updates station names and codes only. `-w 300` refreshes **weather** every five minutes. A directory entry does not guarantee current observations or a forecast.

## Run from source

With Go 1.26 or newer, run these commands in the directory containing `go.mod`:

```sh
go run -buildvcs=false . -s munich
go run -buildvcs=false . -n 1 MUC
go build -trimpath -buildvcs=false -ldflags='-s -w' -o metar .
./metar -V
```

Build the whole package (`.`). Omit `-ldflags='-s -w'` to retain debugging information. Airport and country searches work offline. Weather requests require outbound HTTPS to `aviationweather.gov`.

## Usage

`metar [options] STATION ...` — put options before station names. Case is ignored. `metar muc eddm MUC` requests Munich once. Stations retain their first input position. One request fetches the selected stations together; reports are sorted newest first. By default the program displays up to four METARs and one TAF per station.

| Option | Effect |
|---|---|
| `-c` | Compact table, latest METAR only; overrides `-n` |
| `--stream` | Print two staggered batches as they finish. Order may change. Incompatible with `-j`. |
| `--no-cache` | Bypass local weather cache reads and writes and request network revalidation |
| `-a` | Age in minutes from `obsTime`, in normal or compact METAR output |
| `-n N` | Up to 1–70 METARs per station (default 4) |
| `-m` / `-f` | Only METARs / only forecasts; mutually exclusive |
| `-r` | Raw messages, without headers, colors, calculations or TAF wrapping |
| `-j` | One JSON array per successful request |
| `-t N` | Weather request timeout in seconds (1–60; default 10). For slow responses, try `metar -t 20 DEL PVG BGGH`. |
| `-w N` | Wait 60–86400 seconds after each attempt and repeat; 0 runs once. Stop with Ctrl+C |
| `-v` | Show version, platform, cache age or HTTP status and network timings on stderr |
| `-V` | Print the embedded `VERSION` |
| `--no-color` | Disable terminal colors. Setting `NO_COLOR` also works |
| `--update-stations` | Download the station directory now; use alone |
| `--no-update` | Skip automatic station updates for this run |
| `-s TEXT` | Search airport records by name or code |
| `-lc [TEXT]` | List or filter countries and ISO codes |
| `-la CODE ...` | List airports by ISO country code |
| `-h` | Show help |

Choose one of `-c`, `-r`, `-j`. `-a` requires normal or compact METAR output. `-f` cannot be combined with `-c`. Use lookup modes separately from weather output modes.

For earlier partial results, try `metar --stream DEL PVG BGGH`. The second batch starts one second after the first unless the service has already rejected the request or requested a cooldown. Each batch prints as it finishes. Total time can increase. The default uses one batch and preserves input order. For the smallest overview use `metar -c DEL PVG BGGH`.

### Repeated queries and network delays

`metar -v MUC FRA` and `metar -v FRA MUC` can share a cached response. The app honors the service's freshness limit and response age, capped at 60 seconds. `-v` shows the response age; `-a` shows the age of each observation. For a fresh network request use `metar --no-cache -v MUC FRA`. The station directory has its own `--no-update` switch.

Only requested weather queries are saved under `metar/weather/` in the user cache. Expired reports are reused only after the server confirms they are unchanged (ETag/HTTP 304). Files older than a day are pruned on subsequent cache writes. Delete this directory to clear saved queries. Network diagnostics include DNS, connection, TLS, first-byte wait and download plus processing when applicable.

```sh
metar -s "new york"
metar -lc Germany
metar -la DE AT CH
metar -n 10 -t 8 cdg FACT
metar -f EDDM
metar -c -a -w 300 MUC FRA BER
metar -r -m -n 1 EDDM >> weather.log
metar -r -m EDDM | grep -E 'Q[0-9]{4}'
metar -j -m -n 1 EDDM
```

### Reading the full output

METAR and TAF colors appear in interactive terminals. Forecast changes (`TEMPO`, `BECMG`, `PROB30`, `FM…`) are bold magenta. CAVOK is green; thunderstorms and heavy precipitation are red. Times and the entire remarks section starting at `RMK` are gray. If colors are missing, check `NO_COLOR` and `TERM`.

| Group | Normal | Yellow | Red |
|---|---|---|---|
| Wind or gust, whichever is stronger | Blue below 20 kt | 20 to under 30 kt | 30 kt or higher |
| Temperature minus dew point | Plain above 2°C | Above 1°C through 2°C | 1°C or less |

The same thresholds apply in compact mode. `MPS` and `KMH` are converted to knots for coloring only. These are visual cues, not operational limits.

```text
EDDM (MUC) Munich Airport (Munich), Germany DE (EU) 48.354 11.786
METAR EDDM 281150Z 24008KT 9999 BKN022 04/02 Q1023 NOSIG [WC 1°C | RH 87%] [12 min]
TAF EDDM 281100Z 2812/2918 24008KT 9999 BKN025
    TEMPO 2812/2816 4000 -RA BKN012
    BECMG 2818/2820 26012KT
    PROB30 TEMPO 2902/2906 1200 BR
    FM290800 27015G25KT CAVOK
```

`WC` is wind chill (below 10°C with wind above 5 km/h). `HI` is heat index (at least 27°C, dew point at least 12°C and relative humidity at least 40%). `RH` is estimated relative humidity. Calculations with missing inputs are omitted. Normal terminal output highlights weather groups and ages of 90 minutes or more. Pipes, redirected files, raw and JSON output stay free of color codes.

### Scripts and data availability

JSON stations have `icaoId`, optional `metars` and optional `rawTaf`. Each observation includes `icaoId`, `obsTime` (Unix seconds), `temp`, `dewp`, `wspd` (knots) and `rawOb`. Missing measurements are `null`. With `-w`, each successful refresh emits a separate JSON line. Watch mode respects longer `Retry-After` delays and stops on HTTP 400, 403 or 404. Errors go to stderr. See the [Aviation Weather Center guidelines](https://aviationweather.gov/data/api/#api) for service limits.

Use `-c` or `-n 1` to request only the latest observation per station. `-f` queries the forecast endpoint directly. Multiple observations use `N + 2` hours to accommodate hourly stations. Irregular reporting, data availability and service limits can reduce the count. Some locations do not issue TAFs; use `-m` for observation-only stations.

Exit codes for a single run: **0** success, **1** lookup, network, decoding or missing-report error (partial results may still appear), **2** invalid arguments. Diagnostics go to stderr.

## Development and credits

```sh
go test ./...
go vet ./...
```

CI runs `go test -race ./...` and `go vet ./...` on Go 1.26 and the latest stable Go. Release builds use stable Go. CI checks formatting and runs `govulncheck` before builds, with an additional weekly scan. Dependabot checks Actions and Go modules monthly.

Tests use local fixtures and an HTTP test server. Maintainers can [refresh the bundled directory](util/README.md). When reporting a bug, include the command, version and relevant output.

Original project © Jean-Luc Lacroix, [MIT license](LICENSE). Weather: NOAA Aviation Weather Center. Station data: [OurAirports](https://ourairports.com/data/) and [AviationWeather.gov](https://aviationweather.gov/data/api/).

AI tools assisted with development, testing and documentation of this fork. Weather reports come from AviationWeather.gov.
