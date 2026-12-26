#!/bin/sh
set -eu
cd "$(dirname "$0")"
arch=${GOARCH:-arm64}

# The installer needs the same files as a release, without the archive.
build() {
    (
        cd ../KioskWebApp
        npm ci --no-audit --no-fund
        npm run build
        CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$stage/kiosk" .
        cp -R public "$stage/"
        rm -f "$stage/public/hot"
    )
}

if [ "${1:-}" = --stage ]; then
    stage=${2:?Expected an absolute path for the new staging directory}
    case "$stage" in /*) ;; *) echo "Expected an absolute staging path" >&2; exit 1 ;; esac
    mkdir "$stage"
    build
    exit 0
fi

version=${1:?Usage: build-kiosk.sh VERSION}
echo "$version" | grep -Eq '^[0-9]+[.][0-9]+[.][0-9]+$' || {
    echo "Expected a version such as 1.1.1" >&2
    exit 1
}
archive="$PWD/kiosk-webapp-$version-linux-$arch.tar.gz"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
build
COPYFILE_DISABLE=1 tar -czf "$archive" -C "$stage" kiosk public
echo "Built $archive"
