#!/usr/bin/env bash
# Builds the three bench images: kt-bench/manager:base and kt-bench/worker:base
# from a checkout of kube-trigger upstream main (BASE_SRC, f449e60), and
# kt-bench/manager:engine from a checkout of the engine branch (SRC).
#
# Usage: BASE_SRC=<main checkout> SRC=<engine checkout> build.sh [arch]
set -euo pipefail
BASE_SRC=${BASE_SRC:?checkout of kube-trigger main}
SRC=${SRC:?checkout of the engine branch}
ARCH=${1:-arm64}
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$(mktemp -d)
trap 'rm -rf "$OUT"' EXIT

build() { # <checkout> <package> <binary> <dir>
  mkdir -p "$OUT/$4"
  (cd "$1" && CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -o "$OUT/$4/$3" "$2")
}
build "$BASE_SRC" ./cmd/manager manager base-manager
build "$BASE_SRC" ./cmd/kubetrigger kube-trigger base-worker
build "$SRC" ./cmd/manager manager engine-manager

docker build -q -t kt-bench/manager:base -f "$HERE/Dockerfile.manager" "$OUT/base-manager" >/dev/null
docker build -q -t kt-bench/worker:base -f "$HERE/Dockerfile.worker" "$OUT/base-worker" >/dev/null
docker build -q -t kt-bench/manager:engine -f "$HERE/Dockerfile.manager" "$OUT/engine-manager" >/dev/null
echo "built kt-bench/manager:base kt-bench/worker:base kt-bench/manager:engine ($ARCH)"
