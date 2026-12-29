### 2026-12-29 (v2.12.0, fork)

* Install with `go install github.com/fuelflo/metar/v2@latest`. The module path is now `github.com/fuelflo/metar/v2`.

### 2026-12-29 (v2.11.1, fork)

* Separate airports, and watch mode (`-w`) refreshes, with a blank line in normal output. Compact, raw and JSON output are unchanged.

### 2026-12-28 (v2.11.0, fork)

* Stream multi-station text and compact output by default. Give the first batch 300 ms to catch up before printing out of order. Use `--no-stream` for a single ordered request.
* Show pending stations after 250 ms in interactive terminals. Keep raw and JSON output ordered by default.
* Check both batches for cached weather immediately. When both need a download, start the second after 650 ms. Streaming can show results earlier, though total time may increase.

### 2026-12-28 (v2.10.0, fork)

* Highlight TAF groups in light blue-gray within one hour of each departure or arrival time. Try `metar -f -e 0930,1645 MUC JFK`. The same times apply to every station.
* `-e` (also `--eta`) accepts UTC times in `HHMM` or `HH:MM` format, with an optional `Z`. Earlier clock times refer to tomorrow. Watch mode keeps the selected times fixed.
* Reduce default METAR history from six to four hours and cap explicit history requests at 36 hours. The default output still shows up to four observations per station.

### 2026-12-28 (v2.9.0, fork)

* Reuse matching weather queries for up to 60 seconds when the service permits. Station order no longer changes the cache key. Use `--no-cache` to force a network request.
* Revalidate expired responses using ETags when available. Never fall back to expired reports on network failure.
* Add `--stream` for two staggered batches of stations. Print each batch when ready; the default keeps one batched request and input order.
* **Watch mode change:** `-w` now requires at least 60 seconds. Honor `Retry-After` and stop polling on HTTP 400, 403 or 404.
* Identify the client with a custom User-Agent and show cache age, HTTP status and network phase timings with `-v`.

### 2026-12-28 (v2.8.0, fork)

* Highlight strong winds, gusts and small temperature/dew point spreads. Dim METAR and TAF remarks starting at RMK.
* Fetch only the latest reports for `-c` and `-n 1`, and query forecasts directly with `-f`.
* Reduce startup work for station lookups and omit debug symbols from release binaries.
* Allow 10 seconds by default for weather requests (previously 4). Set `-t` up to 60 seconds. Timeout messages now suggest a longer limit when available.

### 2026-12-28 (v2.7.1, fork)

* Show the Go version and operating system/architecture with `-v`.
* Build release binaries with the latest stable Go toolchain. Building from source now requires Go 1.26 or newer.
* Test Go 1.26 and stable with race detection, check formatting and scan for known vulnerabilities before builds and weekly.
* Check GitHub Actions and Go modules monthly with Dependabot.

### 2026-12-28 (v2.7.0, fork)
* Highlight TAF changes, time periods, weather and temperatures in interactive terminals. Preserve plain and raw output.
* Refresh the bundled directory to 9,126 entries across 249 countries and territories using OurAirports and AviationWeather.gov.
* Add `--update-stations` and `--no-update`. Weather requests refresh the user cache after 90 days; failed automatic attempts retry after seven days.
* Replace the hard-coded source rewrite with validated JSON snapshots. Add tests for all Go packages and revise the user guide.

### 2026-12-28 (v2.6.0, fork)
* Add compact latest observations, optional age, terminal colors, multiline TAFs and labeled weather factors.
* Add JSON, watch mode and version output. Move optional timings to stderr. Keep raw output clean.
* Resolve aliases before deduplication, retain input order, sort observations and lookup results, extend history for hourly stations and report missing data with nonzero exit status.
* Split the Go sources, embed VERSION, add offline tests and build six downloadable GitHub Actions artifacts.

### 2025-10-27 (v2.5.0)
* Fixed the "Page Not Found" error caused by changes in the new AviationWeather.gov API.
* The new API discontinued support for the CSV file format — switched to JSON and refactored the code accordingly.

### 2023-10-18 (v2.4.5.2)
* Solved the "Page Not Found" error message due to the changes in the aviationwheather.gov new API

### 2023-07-28 (v2.4.5)
* Corrected typo in warning for non METAR stations

### 2022-02-21 (v.2.4.4)
* Updated airport list due to incorrect ICAO codes in the NOAA list.

### 2020-07-18 (v2.4.2)
* add station coordinates to ad_list

### 2020-07-08 (v2.4.1)
* updated airport list by removing the non-METAR stations from the list (source NOAA)

### 2020-07-06 (v2.4)
* added -m and -f options (METAR or TAF only)
* added -lc and -la options (list countrues and list country airports)
* various cleanups and refactoring.

### 2020-06-17 (v2.3)
* added "super raw" output option (-rr)

### 2020-06-07 (v2.1)
* added a couple of new stations
* changed maximum number of METARs to 70
* changed default timeout to 2 sec.
* added option -t (timeout)
* code optimization and clean up 

### 2017-04-15
* added new Dakar (Senegal) airport

### 2016-10-19
* added raw output option
* added option for min/max number of metars
* Various optimisation and bug correction

### 2016-10-06
 * Code clean up and optimization

### 2016-09-30
 * Output in the same order than arguments
 * added http error handeling (timeout, http errors)
 * two tafs latest instead of latest one (trend)
 * Correction of various bugs and code optimization
