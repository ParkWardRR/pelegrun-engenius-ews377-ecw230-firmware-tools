#!/usr/bin/env bash
# Build cross-compiled release artifacts into dist/ with a SHA256SUMS manifest.
#
#   pelegrun (Go)  — three CLI utilities (discover, envcheck, redact)
#   quarry  (Rust) — the core image re-head + serial tool
#
# Usage:  scripts/dist.sh [version]   (version defaults to `git describe`)
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT="dist"
rm -rf "$OUT"
mkdir -p "$OUT"
echo "building pelegrun-ap-hk07-firmware-tools $VERSION → $OUT/"

# ---- pelegrun (Go) : os/arch matrix ----
GO_TARGETS=(
  "darwin/arm64" "darwin/amd64"
  "linux/amd64"  "linux/arm64"
  "windows/amd64"
)
for t in "${GO_TARGETS[@]}"; do
  os="${t%/*}"; arch="${t#*/}"
  ext=""; [ "$os" = "windows" ] && ext=".exe"
  bin="$OUT/pelegrun-${os}-${arch}${ext}"
  ( cd go && GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w -X main.Version=${VERSION#v}" \
      -o "../$bin" ./cmd/pelegrun )
  echo "  pelegrun  $os/$arch"
done

# 32-bit Raspberry Pi OS: armv7 covers the Pi 2-5 32-bit images, armv6 the
# Pi 1 / Zero / Zero W. (64-bit Pi OS is served by linux/arm64 above.)
for v in 7 6; do
  ( cd go && GOOS=linux GOARCH=arm GOARM="$v" CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w -X main.Version=${VERSION#v}" \
      -o "../$OUT/pelegrun-linux-armv$v" ./cmd/pelegrun )
  echo "  pelegrun  linux/armv$v"
done

# ---- quarry (Rust) : host build + the static Raspberry Pi targets ----
# quarry has no C dependencies, so rustup's self-contained musl targets link
# with the bundled `rust-lld` — no cross toolchain, and one static file per Pi
# architecture that runs on bullseye, bookworm and trixie alike.
if command -v cargo >/dev/null; then
  cargo build -p quarry --release --quiet
  host="$(rustc -vV | sed -n 's/host: //p')"
  cp "target/release/quarry" "$OUT/quarry-${host}"
  echo "  quarry   $host (host)"

  if [[ " $* " != *" --no-pi "* ]] && command -v rustup >/dev/null; then
    for t in aarch64-unknown-linux-musl armv7-unknown-linux-musleabihf arm-unknown-linux-musleabihf; do
      [ "$t" = "$host" ] && continue
      rustup target add "$t" >/dev/null 2>&1 || { echo "  skip     $t (rustup target add failed)"; continue; }
      RUSTFLAGS="-Clinker=rust-lld" cargo build -p quarry --release --quiet --target "$t"
      cp "target/$t/release/quarry" "$OUT/quarry-$t"
      echo "  quarry   $t (static)"
    done
  fi
fi

# ---- checksums ----
( cd "$OUT" && shasum -a 256 * > SHA256SUMS ) 2>/dev/null || \
  ( cd "$OUT" && sha256sum * > SHA256SUMS )
echo "wrote $OUT/SHA256SUMS"
ls -1 "$OUT"
