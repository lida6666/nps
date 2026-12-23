#!/usr/bin/env bash
# Run from the repository root on Linux.
set -euo pipefail

export GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
version=$(cat release/autossl/VERSION)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+-[1-9][0-9]*$ ]]
base=${version%-*}
grep -Fqx "const VERSION = \"$base\"" lib/version/version.go

go version
go test -mod=readonly -count=1 -timeout=120s ./client ./lib/file ./server ./server/proxy ./web/controllers
go mod verify
test -s web/static/app/app.js
test -s web/static/app/app.css
test -s web/static/page/languages.xml
node --check web/static/app/app.js

out="$PWD/dist/autossl"
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
mkdir -p "$out"
cp LICENSE release/autossl/README-AutoSSL.md "$stage/"
for target in linux windows; do
  bin=nps
  if [[ "$target" == windows ]]; then bin=nps.exe; fi
  GOOS="$target" go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags='-s -w' -o "$stage/$bin" ./cmd/nps/nps.go
  go version -m "$stage/$bin" | grep -F "GOOS=$target"
  go version -m "$stage/$bin" | grep -F "GOARCH=amd64"
done
"$stage/nps" -version | grep -F "Version: $base"

# Use an explicit file list, even if running in a checkout with live credentials.
(
  cd "$stage"
  chmod 755 nps
  tar -czf linux_amd64_server.tar.gz nps LICENSE README-AutoSSL.md
  zip -q -X windows_amd64_server.zip nps.exe LICENSE README-AutoSSL.md
  tar -xOzf linux_amd64_server.tar.gz nps | cmp - nps
  unzip -p windows_amd64_server.zip nps.exe | cmp - nps.exe
  sha256sum linux_amd64_server.tar.gz windows_amd64_server.zip > SHA256SUMS.txt
  cp linux_amd64_server.tar.gz windows_amd64_server.zip SHA256SUMS.txt "$out/"
)
