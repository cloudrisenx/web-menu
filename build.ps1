# Build SAY untuk Raspberry Pi 2 (armv7) di PC lewat Docker. Hasil: out\say dan out\say-img
# Pakai:  .\build.ps1          (butuh Docker Desktop berjalan)
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$out  = Join-Path $root 'out'
New-Item -ItemType Directory -Force $out | Out-Null

function Run-Docker { docker @args; if ($LASTEXITCODE -ne 0) { throw "docker gagal ($LASTEXITCODE)" } }

Write-Host '== Go (kompilasi silang armv7, tanpa CGO) =='
Run-Docker run --rm -v "${root}:/src" -v "${out}:/out" -v say-gomod:/go/pkg/mod -v say-gocache:/root/.cache/go-build -w /src `
  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=arm -e GOARM=7 golang:latest `
  sh -c 'GOARCH=$(go env GOHOSTARCH) GOARM= go test ./... && go build -trimpath -ldflags "-s -w" -o /out/say .'

Write-Host '== Rust say-img (kompilasi silang armv7, linker gcc-arm-linux-gnueabihf) =='
Run-Docker run --rm -v "${root}\tools\say-img:/src" -v "${out}:/out" -v say-cargo:/usr/local/cargo/registry -v say-target:/target -w /src `
  -e DEBIAN_FRONTEND=noninteractive -e CARGO_TARGET_DIR=/target `
  -e CARGO_TARGET_ARMV7_UNKNOWN_LINUX_GNUEABIHF_LINKER=arm-linux-gnueabihf-gcc `
  -e CC_armv7_unknown_linux_gnueabihf=arm-linux-gnueabihf-gcc rust:latest `
  sh -c 'apt-get update -qq && apt-get install -y -qq gcc-arm-linux-gnueabihf >/dev/null && rustup target add armv7-unknown-linux-gnueabihf && cargo build --release --target armv7-unknown-linux-gnueabihf && cp /target/armv7-unknown-linux-gnueabihf/release/say-img /out/'

Write-Host '== Periksa arsitektur =='
Run-Docker run --rm --platform linux/arm/v7 -e DEBIAN_FRONTEND=noninteractive -v "${out}:/o" debian:trixie-slim sh -c 'apt-get update -qq >/dev/null && apt-get install -y -qq file >/dev/null 2>&1 && file /o/say /o/say-img'
Get-ChildItem $out | Format-Table Name, Length
