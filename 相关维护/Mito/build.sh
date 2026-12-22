#!/bin/sh
# For the maintainer on macOS, with Go and the Apple Command Line Tools.
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off
out=$(mktemp -d "../Mito-build.XXXXXX")
cp ../../Atlas.html "$out/Atlas.html"
digest=$(shasum -a 256 "$out/Atlas.html" | cut -d ' ' -f 1)
go test .
go vet .
build(){
 GOOS="$1" GOARCH="$2" go build -trimpath -buildvcs=false -ldflags "-s -w -X main.pageDigest=$digest" -o "$out/$3" .
}
build darwin arm64 mac-arm
build darwin amd64 mac-intel
lipo -create "$out/mac-arm" "$out/mac-intel" -output "$out/Mito-Mac"
codesign --force --sign - --identifier edu.metabolism.atlas.mito --timestamp=none "$out/Mito-Mac"
codesign --verify --all-architectures --strict "$out/Mito-Mac"
build windows amd64 Mito-Windows.exe
build windows arm64 Mito-Windows-ARM64.exe
cp README.txt "$out/README.txt"
(cd "$out" && zip -q -9 -X Atlas-Mito.zip Atlas.html README.txt Mito-Mac Mito-Windows.exe Mito-Windows-ARM64.exe && zip -q -9 -X Atlas-Offline.zip Atlas.html)
echo "$out"
