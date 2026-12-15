<div align="center">

# Pelegrún · ap-hk07 firmware tools

No-brick toolkit to cross-flash and recover **EnGenius/Senao ap-hk07** access
points (EWS377AP v3 · EWS377-FIT · ECW230v3 · IPQ807x) over the network — no
UART required. One-field firmware re-head, Code27 serial provisioning,
bootloader env safety gate, and firmware family fingerprinting. Rust + Go.

It knows of the **ECW336** for exactly one reason: to refuse it. That SKU
(`291`) is a different board — [see below](#not-this-board-the-ecw336) — and its
own tooling is
[engenius-ecw336-wifi6e-firmware-tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools).

[![License: Blue Oak 1.0.0](https://img.shields.io/badge/License-Blue_Oak_1.0.0-0a7bbb.svg)](LICENSE)
[![CI: local](https://img.shields.io/badge/CI-local%20(make%20ci)-informational.svg)](Makefile)
[![Release](https://img.shields.io/github/v/release/ParkWardRR/pelegrun-ap-hk07-firmware-tools?color=success)](https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools/releases)
[![Unofficial](https://img.shields.io/badge/vendor-unofficial-lightgrey.svg)](SAFETY.md)

![Rust](https://img.shields.io/badge/Rust-core-000000?logo=rust&logoColor=white)
![Go](https://img.shields.io/badge/Go-TUI%20%2B%20CLI-00ADD8?logo=go&logoColor=white)

<br/>

<img src="docs/tour.gif" alt="Pelegrún TUI dashboard" width="760"/>

<br/>

[![Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-ff69b4?logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI+PHBhdGggZD0iTTEyIDJhMTAgMTAgMCAxIDAgMCAyMCAxMCAxMCAwIDAgMCAwLTIweiIgZmlsbD0id2hpdGUiLz48L3N2Zz4=)](https://github.com/charmbracelet/bubbletea)

</div>

### TUI screenshots

<table>
<tr>
<td><img src="docs/screenshots/01-discover.png" alt="Discover — fingerprint firmware family" width="420"/></td>
<td><img src="docs/screenshots/04-safeguards.png" alt="Safeguards — why it can't brick" width="420"/></td>
</tr>
<tr>
<td><img src="docs/screenshots/05-identity.png" alt="Identity — mint a unique serial" width="420"/></td>
<td><img src="docs/screenshots/06-install.png" alt="Install — no-UART A/B flash" width="420"/></td>
</tr>
</table>

<details>
<summary>All 8 TUI screens</summary>

| Step | Screen | What it does |
|------|--------|--------------|
| 1 | Discover | Fingerprints the firmware family (Cloud · EWS/LuCI · FIT) |
| 2 | Connect | How to reach each family — SSH on **:8822**, not 22 |
| 3 | Console | When the network won't do: UART wiring, pinouts, the keys never to press |
| 4 | Back Up | Required read-only evidence bundle before flashing |
| 5 | Safeguards | Why the tool can't brick: append-only env gate |
| 6 | Identity | Mint a unique, collision-checked serial |
| 7 | Install | No-UART A/B flash: write the spare slot, reboot |
| 8 | Verify | Confirm the device came back as intended |

Navigate `↑↓` / `jk`, jump `g`/`G`, quit `q`.

The screenshots above were captured before the Console screen was added, so
their footers still count seven steps.

</details>

---

> **Cross-flashing can brick hardware.** Pelegrún is designed so the common
> mistakes aren't reachable (see [the two invariants](#the-two-invariants)), but
> firmware work is never zero-risk. Read [`SAFETY.md`](SAFETY.md) and the
> [scope/legal](#scope--legal) notes first. Unofficial — not affiliated with
> EnGenius or Senao. For hardware you own. What's next, what isn't, and the
> known gaps: [`ROADMAP.md`](ROADMAP.md).
>
> And when a unit does need a serial console — a dead board, or the ECW cloud
> firmware that has no usable shell — `pelegrun uart` and
> [`docs/UART.md`](docs/UART.md) carry the bench notes: 3.3 V wiring, the
> per-board header pinouts (including the `UART_BT` decoy next to `J2`), the
> checks that tell a wiring fault from a lying capture from a dead board, and a
> read-only three-phase first session.

## Why

The EWS377AP v3, EWS377-FIT, and ECW230v3 are the **same board** (Qualcomm
IPQ807x, Senao `ap-hk07`). Cross-flashing between them requires changing one
4-byte header field (`product_id`). But the manual path is easy to get wrong: a
stray `setconfig` wipes the bootloader env, a hand-rebuilt env bricks the boot
slot, SSH is on **port 8822**, and adoption fails silently on a blank serial.
Pelegrún encodes the safe path so those mistakes aren't reachable.

**The entire conversion is network-only** — SSH to set the serial, then upload
the patched image via the web GUI. No UART, no physical access needed.

## The two invariants

Two rules keep a failed flash recoverable over the network:

1. **Writes go to the `INACTIVE` A/B slot.** The working slot stays bootable — a
   bad image is undone with a factory-reset hold.
2. **The bootloader env is `APPEND-ONLY`.** The tool only adds single fields to an
   env it has *verified complete*; it **cannot** erase it or save a partial one.

**When UART *is* required:** only when the network path is already gone — a
wiped bootloader env, a rootfs that won't boot, or a first flash of an unproven
model as a safety net. **Plus one firmware-line exception** — see below.

## Not this board: the ECW336

The **ECW336** (Wi-Fi 6E) shares this generation's SoC and a byte-identical
Senao container — same XOR key, same header — so this tool can *read* its
firmware fine. It is **not** the same board, and the labels actively mislead:
the DTB a live ECW336 boots sits in a config slot *named* `hk07` and even
carries `model = "…IPQ8074/AP-HK07"`, while its machine-readable id says

```
compatible = qcom,ipq8074-ap-hk01-c6, qcom,ipq8074-hk01, qcom,ipq8074
```

Senao writes its own board content into a generic QSDK slot (the stock kernel
ships ~25 of them), so neither the slot name nor the `model` string is an
identity — that same `AP-HK07` string appears in the EWS377-FIT's DTB. **Read
`compatible`**, as OpenWrt's `board_detect` does. `machid` will not separate
them either: both report `machid=0x8010006`, differing only in `hw_id`
(`01010123` vs `0101012B`).

So `quarry rehead` **refuses** 291 in either direction, and that is all this
repo has to say about it. The tooling, the bench evidence, the NAND layout, the
`E4T` serial code and the UART notes live in
**[engenius-ecw336-wifi6e-firmware-tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools)**.

One thing from that work does apply here, because it is about the *firmware
line* rather than the board:

| firmware line | remote shell | consequence |
|---|---|---|
| FIT / EWS builds (what this tool targets) | **SSH on port 8822**, works | conversion is network-only, as documented above |
| ECW cloud builds (stock ECW230v3, stock ECW336) | **none usable** | UART needed for env changes |

On a stock ECW cloud build, `POST /api/mgm/ssh {"enable":true}` really does start
dropbear — port 22 opens and answers `SSH-2.0-dropbear` — but every login is
refused: `root` → `"Not support for root account."`, `admin` → likewise. It is
not a passwd problem (`/etc/passwd` gives both uid 0 and `/bin/ash`) and there is
no second port. Point this tool at an ECW-line device still on cloud firmware
and you should budget a UART session; adoption onto a private controller also
needs the u-boot env `cloud_id=3` (`force_ac` and mDNS are not substitutes until
that is set). See
[engenius-field-guide → `ecw-private-cloud-mode`](https://github.com/ParkWardRR/engenius-field-guide/blob/main/ecw-private-cloud-mode.md).

## Quick start

```console
# Patch an ECW230v3 image to flash from EWS firmware (product_id 284 → 282)
$ quarry rehead ecw230v3-v1.8.114-1.bin patched.bin --to 282

# Inspect any Senao image header
$ quarry inspect patched.bin

# Generate a unique serial and snextra for the target model
$ quarry serial  --model X42 --prefix EPC1 --seq 1      # sequence -> 4 base-27 digits
$ quarry snextra --model X42 --prefix EPC1 --seq 1      # that serial + eight '*'

# Migrating an existing unit: keep its prefix and sequence, change only --model
$ quarry serial  --model X45 --prefix 26A0 --suffix 111D

# Convert a legacy 9-char serial, as the stock snconverter.sh does
$ quarry serial  --model EWS377APv3 --from-legacy 228001234   # -> 2280X441DL2L

# Audit one: validity, model, and whether it matches the factory layout
$ quarry check   SWLWX420001T

# Fingerprint what firmware an AP is running
$ pelegrun discover http://192.168.1.1

# Check bootloader env safety before writing
$ pelegrun envcheck env-dump.txt

# Scrub secrets before sharing a log
$ pelegrun redact bundle.txt --mac --value <serial>

# Before you open a case: console wiring, header pinouts, a read-only first session
$ pelegrun uart

# Launch the TUI dashboard
$ pelegrun
```

**Product ids:** `282` EWS377AP v3 · `300` EWS377-FIT · `284` ECW230v3 · `275` ECW230 · `182` EWS377AP v2 · `285` ECW230S — plus `291` ECW336, known only so it can be refused.
**Model codes:** `X44` EWS377AP v3 · `X45` EWS377-FIT · `X42` ECW230v3 — and they are **not all `X`-prefixed** (`C21` ECW120, `G21` EWS7928P-FIT …), so nothing here assumes a leading `X`.
`hw_id` in the u-boot env (e.g. `0101012B` on the FIT: vendor `0x0101` + `0x012B`=299) is a
*different* number from the header `product_id` (300) — see
[`docs/USAGE.md`](docs/USAGE.md#hw_id-vs-product_id-open-data-request-8).

`quarry products` prints the SKU → board → model-code table, and **`quarry
rehead` refuses to patch an image across boards**: `282`/`300`/`284` are one
board, the ECW336's `291` is another, and a re-head rewrites only the SKU gate —
the payload keeps the donor's device tree either way.

## Install

Prebuilt binaries are attached to the
[latest release](https://github.com/ParkWardRR/pelegrun-engenius-ews377-ecw230-firmware-tools/releases/latest).
Both tools are single static files with no runtime dependencies — download the
pair for your machine and **verify the checksums**:

```console
$ R=https://github.com/ParkWardRR/pelegrun-engenius-ews377-ecw230-firmware-tools/releases/latest/download
$ curl -LO $R/pelegrun-linux-amd64
$ curl -LO $R/quarry-x86_64-unknown-linux-musl
$ curl -LO $R/SHA256SUMS
$ sha256sum -c SHA256SUMS --ignore-missing
$ chmod +x pelegrun-linux-amd64 quarry-x86_64-unknown-linux-musl
```

`pelegrun` ships for `darwin-arm64`, `darwin-amd64`, `linux-amd64`,
`linux-arm64`, `linux-armv7`, `linux-armv6` and `windows-amd64`; `quarry` is
named by Rust target triple — `aarch64-apple-darwin`, `x86_64-apple-darwin`,
`x86_64-unknown-linux-musl`, `aarch64-unknown-linux-musl`,
`armv7-unknown-linux-musleabihf`, `arm-unknown-linux-musleabihf` (all static) and
`aarch64-unknown-linux-gnu`.

### Raspberry Pi OS

A Pi with a USB-TTL adapter in it is the natural machine for this work, so it is
supported out of the box: the Pi builds are **statically linked**, which means the
same file runs on bullseye, bookworm and trixie with nothing to install and no
glibc version to match.

```console
$ R=https://github.com/ParkWardRR/pelegrun-engenius-ews377-ecw230-firmware-tools/releases/latest/download
$ case "$(uname -m)" in \
    aarch64) P=linux-arm64;  Q=aarch64-unknown-linux-musl ;; \
    armv7l)  P=linux-armv7;  Q=armv7-unknown-linux-musleabihf ;; \
    armv6l)  P=linux-armv6;  Q=arm-unknown-linux-musleabihf ;; \
  esac
$ curl -LO $R/pelegrun-$P && curl -LO $R/quarry-$Q && curl -LO $R/SHA256SUMS
$ sha256sum -c SHA256SUMS --ignore-missing
$ chmod +x pelegrun-$P quarry-$Q
$ ./pelegrun-$P uart
```

`uname -m` reports `aarch64` on the 64-bit image, `armv7l` on the 32-bit image
for a Pi 2–5, and `armv6l` on a Pi 1 / Zero / Zero W.

From source: `cargo build --release -p quarry` (Rust) and `cd go && go build ./cmd/pelegrun` (Go);
`scripts/dist.sh` builds the host, every Go target and the three static Pi
targets. The Pi builds need no cross toolchain — neither tool has C
dependencies, so rustup's self-contained musl targets link with the bundled
`rust-lld` (`rustup target add aarch64-unknown-linux-musl`, then
`RUSTFLAGS=-Clinker=rust-lld cargo build --release -p quarry --target …`).

## Architecture

```mermaid
flowchart LR
  U([operator]) --> Q[quarry · Rust<br/>re-head + serial]
  U --> P[pelegrun · Go]
  P --> E[eyas · fingerprint]
  P --> H[hood · env gate]
  P --> R[redact · scrub]
  H -. fragile? .-> X[[refuse / stop]]
```

| Component | Role | Lang |
|---|---|---|
| **quarry** | Image header re-head, Code27 serial, snextra, inspect | Rust |
| **pelegrun** | TUI dashboard + CLI subcommands | Go |
| **eyas** | Fingerprint firmware family (Cloud · EWS/LuCI · FIT) | Go |
| **hood** | Bootloader env completeness gate | Go |
| **redact** | Secret scrubbing for logs and support bundles | Go |
| **band** | Code27 serial math (Go port of quarry's serial module) | Go |

## OpenWrt

For running **OpenWrt** on the EWS377AP v3, see the dedicated repo:
**[ews377apv3-openwrt](https://github.com/ParkWardRR/ews377apv3-openwrt)** —
porting plan, install guide, hardware reference, and community builds.

## Build & test

CI is **local only** — no GitHub Actions. `make` drives both languages:

```console
make ci            # fmt-check + lint + tests (race)
make test          # cargo test + go test
make dist          # cross-compiled binaries + SHA256SUMS → dist/
make tui           # run the dashboard
```

Run `make hooks` once per clone to gate `git push` on a green `make ci`.

## Scope & legal

Unofficial community tooling for **interoperability and self-hosting on hardware
you own**. "EnGenius" and "Senao" are trademarks of their owners, used only to
name the affected products; no endorsement or affiliation is implied. **No vendor
firmware is redistributed here** — you supply your own images. Do not use this for
warranty fraud, evading paid licensing on hardware you don't own, or defeating
theft protection. Cross-flashing/synthetic serials are unsupported and may void
warranty/support. No warranty; use at your own risk. See [`SAFETY.md`](SAFETY.md).

## Credits

Born from a real cross-flash + recovery saga documented in the
[engenius-field-guide](https://github.com/ParkWardRR/engenius-field-guide),
building on [DaveCorder's EnGenius notes](https://github.com/DaveCorder/EnGenius).
TUI by [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## License

[Blue Oak Model License 1.0.0](LICENSE).
