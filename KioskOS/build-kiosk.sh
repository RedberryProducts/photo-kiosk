#!/bin/sh
set -eu
cd "$(dirname "$0")"
version=${1:?Usage: build-kiosk.sh VERSION}
echo "$version" | grep -Eq '^[0-9]+[.][0-9]+[.][0-9]+$' || {
    echo "Expected a version such as 1.1.1" >&2
    exit 1
}
arch=${GOARCH:-arm64}
archive="$PWD/kiosk-webapp-$version-linux-$arch.tar.gz"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

cd ../KioskWebApp
npm ci
npm run build
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$stage/kiosk" .
cp -R public "$stage/"
rm -f "$stage/public/hot"

COPYFILE_DISABLE=1 tar -czf "$archive" -C "$stage" kiosk public
echo "Built $archive"
