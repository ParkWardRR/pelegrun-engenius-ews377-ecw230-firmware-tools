# Roadmap

What Pelegrún does today, what is next, and what it will not do. Dates are when
something was verified on hardware, not when it was planned.

The organising principle: **a cross-flash should not need a soldering iron, and
the mistakes that brick these APs should not be reachable.** Every item is judged
against those two sentences. The UART notes exist for the days the first one
fails; the refusals exist so the second one holds.

---

## What ships today

Two binaries: `quarry` (Rust, header and serial math) and `pelegrun` (Go, device
workflow + TUI).

| Tool | What it does |
|---|---|
| `quarry inspect` | Parse a Senao image header (`product_id`, `vendor_id`, model, magic), including the XOR-obfuscated OpenWrt `senao-factory.bin` variant |
| `quarry rehead` | Patch `product_id` so a sibling image passes another model's upload gate — and **refuse** when the two SKUs are different boards |
| `quarry verify-ubi` | Which `config@<board>` nodes a factory UBI carries (and why that name is not a board identity) |
| `quarry serial` / `snextra` / `check` / `products` | Code27 serial math, the `snextra` config field, validation, and the SKU → board → model-code table |
| `pelegrun discover` | Fingerprint an AP's firmware family (Cloud · EWS-LuCI · FIT) from its HTTP response |
| `pelegrun envcheck` | Gate on bootloader-env completeness — refuses a write plan against a fragile env |
| `pelegrun uart` | Serial console: wiring, per-board pinouts, the checks that tell a wiring fault from a dead board, a read-only first session |
| `pelegrun redact` | Scrub passwords, tokens, MACs and custom values from a log before you share it |
| `pelegrun plan` | The four-rung safety ladder |
| `pelegrun` (no args) | Eight-screen TUI dashboard rendering live output from the real packages |

### The two invariants

1. **Write the INACTIVE A/B slot.** The working slot stays bootable.
2. **The bootloader env is APPEND-ONLY.** Never erase, never rebuild from
   scratch — a valid-but-incomplete env is what bricks a unit.

Enforced in `hood`, demonstrated on the Safeguards screen, documented in
[`SAFETY.md`](SAFETY.md).

---

## Shipped

### v0.9.0 — Raspberry Pi OS out of the box

A Pi is what is usually already sitting next to the bench with a USB-TTL adapter
in it, and it is a fine place to run a flash from. The release now carries
**static musl `quarry` builds and `GOARM`-correct `pelegrun` builds for every
Raspberry Pi OS image**, running unmodified on bullseye, bookworm and trixie — no
glibc version to match, nothing to install:

| image | `pelegrun` | `quarry` |
|---|---|---|
| 64-bit (Pi 3/4/5, Zero 2 W) | `pelegrun-linux-arm64` | `quarry-aarch64-unknown-linux-musl` |
| 32-bit (Pi 2–5) | `pelegrun-linux-armv7` | `quarry-armv7-unknown-linux-musleabihf` |
| 32-bit (Pi 1, Zero, Zero W) | `pelegrun-linux-armv6` | `quarry-arm-unknown-linux-musleabihf` |

Also fixed: `quarry products | head` used to panic with an EPIPE write error
instead of exiting quietly.

### v0.8.0 — console knowledge (2026-12-14)

`pelegrun uart` and [`docs/UART.md`](docs/UART.md): the reasons not to open the
case, 3.3 V wiring at 115200 8N1, the per-board pinouts (the FIT's silkscreen
arrow, the v3's `J2 UART` and the `UART_BT` decoy beside it), the four checks
that tell a wiring fault from a lying capture from a dead board, interrupting
each bootloader generation, a read-only three-phase first session, and the
chunked NAND read the 512 MiB FIT units need because `fdtcontroladdr` sits inside
the obvious load region. A **Console** screen joined the TUI between Connect and
Back Up. Corrected the framing that told you to require `IPQ807x# ` back as proof
of a link: that string is a u-boot-generation trait, not a board identity.

### v0.7.0 — the ECW336 split (2026-12-14)

`291` / `E4T` / `ap-hk01-c6` moved to
[its own repo](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools).
What stays here is the **refusal**: `quarry` still knows `291` is a foreign board,
so `rehead` declines it in both directions. Deleting that knowledge would make the
id unknown and silently stop the guard firing.

### v0.6.0 — binaries that actually exist (2026-12-14)

v0.1.0–v0.4.0 told people to `curl` a prebuilt binary and attached none. Nine
assets plus `SHA256SUMS`, each built and run before the tag.

### Earlier phases

| Phase | What shipped |
|---|---|
| Core math (`quarry`) | Header re-head, Code27 serial, property tests, real-image validation |
| Firmware fingerprint (`eyas`) | Cloud / EWS-LuCI / FIT from an HTTP response |
| Network access (`jess`) | SSH on :8822, cloud GUI API, LuCI HTTP client |
| Env safety (`hood`) | Append-only gate, completeness check, A/B slot reading |
| Serial provisioning (`band`) | Unique serials, collision preflight, parity with quarry |
| Backup data (`mews`) | MTD partition + config evidence bundle format |
| Secret scrubbing (`redact`) | Structural secrets + MAC + custom values |
| TUI (Bubble Tea) | Dashboard screens driven by live package output |

---

## Next

Ordered by how much risk each removes, not by how interesting it is.

### 1. CI, finally

There are no workflows in this repo. Every release so far was built and tested by
hand on one machine, which is exactly how v0.1.0–v0.4.0 came to promise binaries
that weren't there. A workflow that runs `go test -race`, `cargo test`, clippy
and `gofmt` on every push, and builds the full matrix on a tag, is overdue.

One trap for whoever writes it: the Go parity test execs the `quarry` binary, so
a glibc build inside an Alpine container fails with a bare "no such file or
directory" that reads like a missing file. Build `quarry` for musl and pass
`QUARRY_BIN`.

### 2. Regenerate the TUI screenshots

The committed PNGs still read "Step N of 7" — they predate the Console screen,
and the rasteriser that produced them is not in this repo. Either port that tool
in (it renders `tui.StepFrame` output to a bitmap) or move the README to a
recorded SVG that `termwright` can drive.

### 3. `pelegrun flash`, end to end

The TUI explains the A/B flash and you run it. The pieces to automate it —
family fingerprinting, the env gate, slot selection — are all here and tested.
What is missing is the part that must never be wrong: verifying the written slot
*before* the reboot that commits to it. Until that verification is airtight, the
step stays manual on purpose.

### 4. Read a NAND dump offline

`envcheck` parses console text. The same information sits in a `0:APPSBLENV` dump
as a CRC32 plus NUL-separated `key=value` pairs; parsing it directly would let you
verify a backup is *restorable* rather than merely complete-looking. The ECW336
tool needs the same thing, so it should be one parser used by both.

### 5. A capture linter

`pelegrun uart` describes what a good session looks like. Handed a log, it could
say what is missing — no banner, no `Creating N MTD partitions`, a byte rate that
is arithmetically impossible at 115200 8N1 — which is the review a tired person
skips at the end of a long evening.

### 6. More SKUs, honestly labelled

`quarry products` lists `275` ECW230, `285` ECW230S and `182` EWS377AP v2 as
`unverified` because no DTB was diffed for them. Every one confirmed turns a guess
into a board row; every one disproven is worth more.

### 7. `rehead --help`

Subcommand arguments are positional, and `quarry rehead --help` exits 1
complaining about a missing output path instead of printing usage. Small, and it
wastes someone's first five minutes.

---

## Not planned

- **Writing the bootloader, erasing the env, or anything behind boot-menu `9`
  and `e`.** Not "with a confirmation prompt" — not at all.
- **Cross-board re-heads as anything but a refusal.** `--force-cross-board`
  exists for people who have read why it won't work. It will not become a
  default, a TUI affordance, or a suggestion in an error message.
- **Vendor cloud integration.** Adoption against a self-hosted controller is in
  scope; acting on someone's behalf against EnGenius Cloud is not.
- **Fleet orchestration** — batch execution engines, resumable journals, canary
  rollouts, hardware qualification matrices, support tiers. Wrong size for a tool
  that patches one image at a time; if it is ever needed it belongs in the
  controller or a separate ops tool.
- **Python anywhere in the toolchain.** Rust and Go, by preference of the person
  who maintains this.

---

## Known gaps

- **No CI** (see above). The honest summary: these binaries are hand-built and
  hand-run on one person's bench.
- **The 32-bit Pi binaries were tested under qemu-user**, not on a physical Pi 1
  or Zero. The 64-bit pair is verified on a Pi 5 running trixie.
- **The Go module path is still the old repo name.** Renaming it moves every
  import for no functional gain; GitHub's redirects cover the rest.
- **Three SKUs in `products` are `unverified`** and say so.
