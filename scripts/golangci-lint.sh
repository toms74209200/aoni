#!/bin/sh
set -u

version=v2.15.0
cache=$(go env GOCACHE) || exit 2
bin=$cache/aoni-golangci-lint/$version
if [ ! -x "$bin/golangci-lint" ]; then
  mkdir -p "$bin" || exit 2
  GOBIN=$bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$version || { echo "golangci-lint: cannot install" >&2; exit 2; }
fi
"$bin/golangci-lint" "$@"
