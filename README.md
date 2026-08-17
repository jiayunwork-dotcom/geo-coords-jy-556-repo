# geo-coords

Parse, normalize and validate geographic coordinates (decimal and DMS), and
compute haversine distance and bearing between two points.

## Build

```sh
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
```

## Test

```sh
export GOTOOLCHAIN=local CGO_ENABLED=0
go test ./...
```
