// Package data provides the station catalog and command help.
package data

const Help = `Usage: metar [options] STATION ...
Use IATA or ICAO codes in any case. Put options before station codes.
Default: up to four METARs from the last four hours and one TAF per station.

Weather
  -c              Latest METAR per station as a table
  --stream        Stream two batches (default for normal and compact output)
  --no-stream     Fetch all stations together in input order
  --no-cache      Bypass the local weather cache (normally up to 60 seconds)
  -a              Show observation age in minutes (also with -c)
  -e HHMM,...     Highlight TAF groups within +/-1h of each UTC time (alias --eta)
  -m / -f         Only observations / only forecasts
  -n N            Up to 1..70 METARs; latest only for 1, else N+2 hours (max 36h)
  -t N            Request timeout in seconds (1..60, default 10)
  -w N            Refresh after N seconds (60..86400; 0 runs once). Ctrl+C stops
  -r              Raw messages only
  -j              JSON array of stations, one array per refresh
  --no-color      Disable METAR and TAF colors (also: NO_COLOR)
  -v              Show version, platform, cache and network timings on stderr

Station directory
  -s TEXT         Find a station by name or code
  -lc [TEXT]      List countries and ISO codes, optionally filtered
  -la CODE ...    List stations by country
  --update-stations  Refresh the user station directory now
  --no-update        Skip automatic refresh (normally every 90 days)
  -V              Show version
  -h              Show help

Choose one of -r, -c, -j. Use -a with normal or compact METAR output.
WC = wind chill, HI = heat index, RH = relative humidity.

Examples:
  metar -f -e 0930,1645 MUC JFK
  metar -c -a eddm eddf eddb egll lfpg
  metar --no-stream del pvg bggh
  metar -n 10 tlv EGLL jfk ebbr
  metar -r -n 10 tlv lhr
  metar -t 5 -n 10 tlv lhr
  metar -j -m -n 1 MUC
  metar -s new york
  metar -lc United
  metar -la pt es it

Upstream: https://github.com/esperlu/metar (Jean-Luc Lacroix)
Weather: NOAA AviationWeather.gov. Stations: OurAirports and NOAA.
`
