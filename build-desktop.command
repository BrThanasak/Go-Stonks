#!/bin/zsh
set -eu
cd "${0:A:h}/work"
export GOTOOLCHAIN=local
unset MYGO_UPDATER_PRIVATE_KEY CANDLE_LIVE MYGO_INSPECTOR
command -v go >/dev/null || { print -u2 'Install Go 1.27.3 and put go in PATH.'; exit 1; }
version=$(/usr/bin/plutil -extract version raw -o - mygo.json)
dest=$(mktemp -d "${0:A:h}/../Go-Stonks-build.XXXXXXXX")
packages="$dest/packages"
mkdir "$packages"
go mod download
go mod verify
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.11 build -platform darwin/amd64,darwin/arm64,windows/amd64,linux/amd64 -skip-dmg -skip-installer -sign - -o "$dest/binaries"
prefix="Go-Stonks-$version"
for arch in amd64 arm64; do
  app="$dest/binaries/darwin-$arch/Go Stonks.app"
  name=Intel
  cpu=x86_64
  if [[ "$arch" = arm64 ]]; then name=AppleSilicon; cpu=arm64; fi
  codesign --verify --deep --strict "$app"
  lipo "$app/Contents/MacOS/Go Stonks" -verify_arch "$cpu"
  ditto -c -k --keepParent "$app" "$packages/$prefix-macOS-$name.zip"
done
for os in linux windows; do
  sourceDir="$dest/binaries/$os-amd64"
  targetDir="$dest/$os/Go-Stonks"
  mkdir -p "$targetDir"
  cp -R "$sourceDir/LICENSE" "$sourceDir/licenses" "$targetDir/"
  if [[ "$os" = linux ]]; then
    cp "$sourceDir/go-stonks" "$targetDir/"
    cp assets/icon.png "$targetDir/icon.png"
    COPYFILE_DISABLE=1 tar -czf "$packages/$prefix-Linux-x64.tar.gz" -C "$dest/linux" Go-Stonks
  else
    cp "$sourceDir/Go Stonks.exe" "$targetDir/"
    (cd "$dest/windows" && zip -Xqr "$packages/$prefix-Windows-x64.zip" Go-Stonks)
  fi
done
(cd "$packages" && shasum -a 256 *.zip *.tar.gz > SHA256SUMS.txt)
print "Built packages in $packages"
