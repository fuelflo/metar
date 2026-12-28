# Refresh the bundled station directory

Users can run `metar --update-stations`. This updates only the per-user cache.

Maintainers can replace the snapshot included in future builds. From the module root:

```sh
go run -buildvcs=false ./util
go test -buildvcs=false ./...
go vet -buildvcs=false ./...
```

The tool reads medium and large airports and countries from OurAirports, then adds NOAA METAR stations with usable coordinates and a known country. OurAirports takes precedence for duplicate IATA codes. The tool validates the catalog, writes a temporary file and renames it to `data/stations.json`. Review the changes before shipping a build. No Go source is generated.
