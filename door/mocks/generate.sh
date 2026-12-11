#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
GOWORK=off go tool mockgen -source preflight_probe.go \
	-destination mocks/preflight.go -package mocks
