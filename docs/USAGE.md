# Using Pelegrún

A practical walkthrough: install, the guided TUI, the individual commands, and
how the safe-flash and recovery flows fit together.

> **Unofficial — not affiliated with EnGenius or Senao.** For interoperability
> and self-hosting on hardware you own. Cross-flashing can brick hardware; read
> [`../SAFETY.md`](../SAFETY.md) first.

## Install

### Prebuilt binaries (recommended)

Grab the archive for your platform from the
[latest release](https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools/releases/latest),
then **verify the checksum** before running:

```sh
# example: Apple Silicon macOS
curl -LO https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools/releases/latest/download/pelegrun-darwin-arm64
curl -LO https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools/releases/latest/download/SHA256SUMS
shasum -a 256 -c SHA256SUMS --ignore-missing   # or: sha256sum -c
chmod +x pelegrun-darwin-arm64
./pelegrun-darwin-arm64
```

Binaries are published for `darwin/{arm64,amd64}`, `linux/{amd64,arm64}`, and
`windows/amd64`.

### From source

```sh
git clone https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools
cd pelegrun-ap-hk07-firmware-tools
cd go && go build -o pelegrun ./cmd/pelegrun    # the TUI/CLI (Go)
cargo build -p quarry --release                 # image re-head + serial core (Rust)
```

## The guided TUI

Run `pelegrun` with no arguments to open the dashboard. The sidebar walks the job
in plain steps; each screen shows **live output from the real logic** — including
the safety refusals — not mock data.

| Step | What it does |
|------|--------------|
| **Discover** | Fingerprints the firmware family (Cloud · EWS/LuCI · FIT) from its web UI |
| **Connect** | Shows how to reach each family — SSH is on **:8822**, not 22 |
| **Back Up** | The required read-only evidence bundle to capture *before* flashing |
| **Safeguards** | Why the tool can't brick: the env gate refuses wiped/empty writes |
| **Identity** | Mints a unique, collision-checked serial for the target model |
| **Install** | The no-UART A/B flash: write the spare slot, reboot, re-verify |
| **Verify** | Confirms the device came back as intended; rollback if not |

Navigate with `↑ ↓` (or `j k`), jump with `g` / `G`, quit with `q`.

## Commands

Everything the TUI shows is also scriptable:

```sh
pelegrun discover http://192.168.1.1     # → family + which access adapter to use
pelegrun serial  --model X42 --prefix SWLW --seq 1   # → SWLWX42111DM
pelegrun serial  --model EWS377APv3 --from-legacy 228001234   # → 2280X441DL2L
pelegrun snextra --model X42 --seq 1     # → that serial + eight `*` (field 19)
pelegrun check   EPC1X4200011            # → …valid=true model_code=X42 model=ECW230v3 shape=not-factory
pelegrun envcheck env.txt                # completeness gate; refuses if incomplete
pelegrun redact  bundle.txt --mac --value <serial>   # scrub keys, tokens, serials, identity
pelegrun plan                            # print the ordered, gated flash plan
pelegrun version
```

### The serial grammar `serial` and `snextra` follow

The vendor's own layout, from `/usr/sbin/snconverter.sh` in the stock rootfs:
`YY` + month `1`-`9`/`A`-`C` + factory digit `0` + model code + **4 base-27
digits of sequence** + Code27 check char. Only the last character is ever
validated, so a serial can pass the check and still not be factory-shaped —
these two commands aim for the shape, not just the checksum.

- **`--seq N` encodes the sequence for you**, as the four base-27 digits
  (alphabet `1DK3R5FPWME47GTX8VL2J6C9NQH`, index 0 = `1`, so `--seq 1` → `111D`).
  It wraps at 27⁴ = 531441, exactly as the vendor's `% 531441` does.
- **`--suffix SSSS` passes four characters through verbatim**, for when you are
  copying an existing unit's sequence field rather than numbering a new one.
  Pass one or the other, not both. With neither, you get sequence 1.
- **`snextra` emits a whole serial plus eight `*`** (`26A0X45111DR********`),
  which is the shape real FIT units hold in u-boot field 19. It used to pad
  `prefix + code` with zeros, which left the field with no serial and no check
  character in it — the device's own `/usr/sbin/sncheck.sh` reads that as `NG`.

For a **migration** between hardware-equivalent siblings, don't mint at all:
read the unit's `snextra`, keep its date/factory/sequence, and swap only the
model code, e.g. `X44` → `X45`:

```sh
pelegrun serial --model X45 --prefix 26A0 --suffix 111D   # → 26A0X45111DR
```

A freshly minted serial is a second device as far as the controller is
concerned, and the unit's existing registration will not follow the hardware.

`pelegrun check` / `quarry check` name the model behind a code using an EPC
1.10.0 `models` table (73 codes), so an unfamiliar code usually resolves. Treat
the answer as "what a current controller thinks": codes get retired and reused
(`X25` was EWS330AP, now EWS356-FIT).

### Auditing a serial's shape

`check` also reports `shape=factory` / `shape=not-factory`, with a note per
reason. It is **advisory and never changes the exit status** — that still
depends only on the check character:

```console
$ quarry check SWLWX420001T
valid     : true
shape     : NOT factory-shaped (advisory)
            - positions 1-2 are not a 2-digit year
            - position 3 is not a month (1-9 then A/B/C for Oct-Dec)
            - position 4 is not the factory digit 0
            - positions 8-11 fall outside the Code27 alphabet, so the sequence was not machine-generated
```

Use it to sweep a fleet for units someone has re-stamped by hand, including
anything minted with this toolkit's own pre-2026-11-23 `--suffix 0001` default.
A real unit could in principle carry something unexpected, so treat a note as a
prompt to go look, not as proof.

### Converting a legacy 9-char serial

`--from-legacy` does what the stock firmware's `/usr/sbin/snconverter.sh` does,
and is verified against that script's output (`228001234` + `EWS377APv3` →
`2280X441DL2L`):

```sh
pelegrun serial --model EWS377APv3 --from-legacy 228001234
pelegrun serial --model X44        --from-legacy 228001234   # same, by code
```

`--model` takes a 3-char code or a product name — current controller table
first, then the vendor's legacy one. Name → code is unambiguous even across the
two tables (a test enforces that they never disagree about a name); code → name
is the direction that isn't, so nothing resolves a code through the legacy
table. Unlike the vendor's script, which emits the placeholder `XXX` for a name
it doesn't know, this fails closed. The input's own date and sequence are
carried across, so `--prefix`/`--seq` are rejected alongside it.

`pelegrun envcheck` reads a `fw_printenv` dump (file, or `-` for stdin) and exits
non-zero if the bootloader env is incomplete — the one state that bricks:

```console
$ printf 'ethaddr=00:03:7f:12:3e:87\n' | pelegrun envcheck -
env: INCOMPLETE — missing [active_fw app_part bootcmd]
refuse writes; this env still holds identity variables (ethaddr/hw_id/sn/snextra): do NOT run `env default -a` (it resets them to compiled-in defaults). Restore the saved printenv / APPSBLENV backup instead
```

The required set is `bootcmd`, `active_fw`, `app_part` — what every bootloader
generation needs (the EWS377-FIT's u-boot 2016.01 V2.1.0 has no `rootfsname`, and
neither do the later Senao bootloaders). Pass `--strict` for the older
u-boot 2.0.0 units to also require `rootfsname`.

On success it echoes `hw_id`/`hw_ver`/`pro_id`/`machid` when present, then the two
things you need before writing anything:

```console
$ pelegrun envcheck ecw336-printenv.txt
env: COMPLETE — safe to append individual fields
  hw_id=01010123
  machid=0x8010006
  A/B slot: running FW1 (active_fw=0), flash target FW2
            commit/rollback: fw_setenv active_fw 1
            partition names are slot-relative: "rootfs" is the running slot, "rootfs_1" the target
  controller: cloud_id unset → defaults to EnGenius Cloud; force_ac/DHCP-opt43/mDNS are NOT read in that mode
            to adopt onto a self-hosted controller: fw_setenv cloud_id 3
            no shell on cloud firmware — at the u-boot prompt: setenv cloud_id 3 ; saveenv
```

**`active_fw` is the A/B selector** — settled on hardware, where u-boot prints
`Booting from NAND FW<n>`. `app_part` sits next to it and is *not* the selector
(it stayed `0` across a verified slot switch), and the rootfs's `setconfig 38` /
`/proc/boot_info` code is generic QSDK that is inert on these units. A slot
switch writes `active_fw` and nothing else. If `active_fw` holds anything but
`0` or `1`, `envcheck` says so and names no target: "the inactive slot" is then
unknown, and a flash must not proceed.

`pelegrun redact` always scrubs passwords/tokens, PEM private keys (even
truncated ones), bare base64 key bodies, `snextra=`/`sn=` values, and the
`cert` partition's `SN/MAC/HWID` record; `--mac` additionally scrubs MAC
addresses. **Backups are secrets** — see [`SAFETY.md`](../SAFETY.md#backups-are-secrets);
never attach a raw dump to an issue.

Model codes (the 3 chars at serial positions 5–7): `X41` ECW230 · `X42`
ECW230v3 · `X44` EWS377AP v3 · `X45` EWS377-FIT. Note the codes are **not all
`X`-prefixed** — the ap-hk07 line's `X4n` codes made that look like a rule, while
`C21` (ECW120) and `G21` (EWS7928P-FIT) in the same table are not.
`pelegrun check` and
`quarry check` name the model for a recognised code and say `unknown code`
rather than guessing. See the field guide's
[model-codes](https://github.com/ParkWardRR/engenius-field-guide/blob/main/model-codes.md)
for the full table.

### Image re-head (quarry)

The one-field `product_id` patch that lets a sibling's image pass another model's
upload gate ships as the standalone `quarry` binary:

```sh
quarry inspect firmware.bin             # parse + validate the Senao header
quarry rehead firmware.bin patched.bin --to 284   # ECW230v3; writes only 4 bytes at 0x08
quarry inspect  openwrt-...-senao-factory.bin     # OpenWrt-built image: header auto-decoded
quarry verify-ubi factory.ubi --board hk07,hk08   # every listed FIT config must exist
quarry verify-ubi factory.ubi                     # no --board: just list the FIT configs
quarry products                                   # SKU → board → model-code table
```

**`quarry rehead` refuses a cross-board patch.** `282`/`300`/`284` share the
ap-hk07 board; the ECW336 (`291`) is `ap-hk01-c6`. Because a re-head rewrites
only the SKU gate, the payload still carries the donor's device tree — so
re-heading an ap-hk07 image to `291` produces an image that would give the
ECW336 the wrong ethernet topology (`dp5`+`dp6` instead of `dp4`+`dp5`) and no
Aquantia PHY: an AP that boots with no uplink, on hardware whose only copy of
its MAC is in the bootloader env. `quarry products` lists which SKUs share a
board, and a SKU whose board has not been established reads `unknown` — the
guard then stays out of the way rather than pretending to know.
`--force-cross-board` overrides it, for a deliberate experiment on the inactive
slot with UART attached. If the ECW336 is the board you actually have, use
[its own tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools) instead — they have no re-head at all, because `291`
is the only SKU on that board.

**OpenWrt-built `senao-factory.bin`.** The OpenWrt `senao-header` build step
XOR-obfuscates the header with an 8-byte key (`-m` in `ipq807x.mk`,
`783c9ecf67b359ac`); the on-wire "magic" at `0x5C` is then the key's tail
(`0x67b359ac`) instead of `0x12345678`. `inspect` and `rehead` detect this
automatically with the built-in key, show `xor key`, and `rehead` writes the new
`product_id` XOR'd with the same key (still only 4 bytes) and re-parses the result
to prove it. A different key can be supplied with `--key <16 hex digits>`; a key
that does not decode the header (wrong tail, or an unreadable model string) is
refused rather than silently misdecoding.

**`verify-ubi --board`** takes one name or a comma-separated list and requires
**all** of them; the ECW230v3 image carries two FIT configs (`config@hk07` and
`config@hk08`, since its stock FIT defaults to hk08). Without `--board` it only
lists the configs.

> **Re-heading across SKUs changes only `product_id`.** The payload keeps the
> donor SKU's DTS model, `qcom,ath11k-calibration-variant` and Wi-Fi
> `board-2.bin`. Such an image can boot and bring radios up (on the donor's RF
> data) while reporting the wrong model — fine for a test, **not for a release**.
> The converse also bites: an image with the FIT's variant but another SKU's board
> file has **no radios** (`failed to fetch board data … variant=…`). `quarry` does
> not inspect the payload's variant/board-file identity yet.

**Header `product_id`s** (read from real vendor images; `vendor_id` is `257`
across the line): `282` EWS377AP v3 · `300` EWS377-FIT · `284` ECW230v3 are the
three cross-flash **siblings** (the values you pass to `--to`). Also recognised
for identification only: `275` ECW230, `182` EWS377AP v2, `285` ECW230S — the
last is a related cloud AP, **not** a verified cross-flash target — and `291`
**ECW336**, which is a different board (`ap-hk01-c6`), so it is refused as a
`--to` target from an ap-hk07 image and vice versa. That board's own tooling,
bench evidence and recovery notes live in
[engenius-ecw336-wifi6e-firmware-tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools). The parser is
regression-tested against real firmware with `make test-firmware FW=<dir>`.

### Hardware variants

`hw_id` and the `product_id` above are **different namespaces** (see below), and
recovery steps differ by hardware revision:

| | EWS377AP v3 unit (earlier) | EWS377-FIT unit |
|---|---|---|
| board (`compatible`) | `ap-hk07` | `ap-hk07` |
| RAM | 1 GiB | **512 MiB** |
| u-boot | 2.0.0, `=>`, 5 s "press a key" | **2016.01 V2.1.0, banner `EWS377AP-FIT`, boot menu — press `4`+CR** (never `9` / `e`), `bootdelay=2` |
| prompt | `=>` | `IPQ807x# ` — a u-boot-generation string, **not** a board id (the ECW336 prints the same one) |
| MAC source | ART | **u-boot env + `cert`**; ART has placeholders |
| Stock console | — | **password-protected**; the documented `admin` was rejected on this unit |
| `rootfsname` env var | present | **absent** (healthy) |
| extra partitions | — | `cert`, `userconfig`, `crashdump` (so ART is `mtd12`) |
| TFTP recovery | none found | none found |

Source: the first physical EWS377-FIT — see the
[hardware variants](https://github.com/ParkWardRR/openwrt-engenius-ews377ap-ecw230-ews377fit/blob/main/docs/hardware-variants.md)
write-up in the OpenWrt repo.

> The ECW336 column that used to sit beside these moved to
> [engenius-ecw336-wifi6e-firmware-tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools), along with its
> MTD layout and UART notes. The short version of why: `ap-hk01-c6` keeps its
> only copy of the MAC in the u-boot env, has an `0:ETHPHYFW` partition these
> boards do not, and answers at a different console prompt.

### Identity lives in two places

On the FIT the unit's identity is in **both** the u-boot env (`ethaddr`,
`hw_id`, `hw_ver`, `sn`, `snextra` = 12-char serial + 8 `*`) and the `cert`
partition (`SN/MAC/HWID` text record + the cloud RSA key); the stock
`cloud_guard` compares them at boot (`uboot(SN/MAC/HWID)[…], cert(SN/MAC/HWID)[…],
no problem.`). Things to know:

- **Env `ethaddr`, not ART, is the MAC source** on this hardware. ART starts
  `0xff` with placeholder MACs; u-boot's SROM MAC is the placeholder
  `00:03:7f:ba:db:ad`. Any "preserve the MAC" step must read the env.
- **Untested:** if a new `snextra`/`hw_id` is written to the env (append-only)
  but not to the `cert` record, whether `cloud_guard` / adoption treats env≠cert
  as a failure. Do **not** recommend synthetic serials on the FIT path until
  that is checked on hardware. `pelegrun envcheck` echoes `hw_id`/`hw_ver`/
  `pro_id`/`machid` so you can compare the env against your `cert` record.
- The real FIT serial validates (`quarry check` → `valid: true`, `model_code:
  X45`), so the Code27 math and the `X45` code are confirmed on hardware.
  `quarry`'s `snextra` validation accepts the real `serial + ********` form.

### `hw_id` vs `product_id` (open data request, [#8](https://github.com/ParkWardRR/pelegrun-ap-hk07-firmware-tools/issues/8))

The FIT's env reports `hw_id=0101012B`: vendor `0x0101` (= the Senao `vendor_id`
257) and a low half `0x012B` = **299**, while its Senao header `product_id` is
**300** (`0x012C`). Whether that is a separate hardware numbering, an off-by-one,
or a board-revision difference is unknown. If you own another SKU, please add
read-only values for `printenv hw_id hw_ver pro_id machid`, the `product_id`
`quarry inspect` shows on that unit's own official image, and whether `upload.cgi`
accepted a re-headed image on that exact unit. Until then treat `hw_id` as
informational; `pelegrun envcheck` displays it.

## The two invariants (why it won't brick)

1. **Writes go to the `INACTIVE` A/B slot.** The running slot stays bootable — a
   bad image is undone with a factory-reset hold.
2. **The bootloader env is append-only.** The tool only adds fields to an env it
   has verified complete; it can't erase it or save a partial one. A
   valid-but-incomplete env is the single thing that bricks, and the code is
   structurally incapable of producing one.

## If it won't boot (UART recovery)

Rarely needed, but if a board is truly dead you'll want a USB-TTL adapter on the
console header. The recovery steps are:

1. **Env repair:** restore the saved `printenv` / APPSBLENV backup first.
   `env default -a` is a last resort — it resets `ethaddr`, `hw_id`, `sn` and
   `snextra` to compiled-in defaults (the stock `cloud_guard` cross-checks them
   against the `cert` partition). If you must: `env default -a` (RAM only) →
   re-enter the identity vars from your backup → `env save` → `env load` →
   verify → **cold boot** (full power removal, not just `reset`).
2. **TFTP re-flash:** point the board's u-boot at your machine and serve it a
   known-good image via a TFTP server.

### UART notes for the newer (EWS377-FIT, u-boot 2.1.0) hardware

- **Catch the boot menu:** send `4` repeatedly from the moment `U-Boot 2016.01`
  appears. The usual "press any key" spam does nothing; never press `9` or `e`.
- **Chunk NAND reads.** Do not `nand read` a whole 111 MiB slot at once on a
  512 MiB unit: `fdtcontroladdr=4a970ec0` lies inside `0x44000000 + 0x6f00000`, so
  the read overwrites u-boot's own FDT and the AP resets mid-backup (to stock,
  harmlessly). Use chunks ≤ 32 MiB to `0x44000000` and join them on the server.
- **No `saveenv` if `active_fw` is already `0`.** `nand write` needs none, which
  keeps the env (and the MAC/identity vars) untouched. Verify with `nand read` +
  `cmp.b` instead.
- **The stock console rejected the documented `admin` login** on this unit, and
  SSH `:8822` on stock was not tested — treat "root/admin on reset units" as
  **unverified** for the FIT.
- Power-cycling into u-boot stops the stock OS and its Wi-Fi, which matters if the
  unit is on a LAN you care about.

Console wiring, the per-board header pinouts, the checks that tell a wiring
fault from a lying capture from a dead board, and a read-only three-phase first
session are in [`UART.md`](UART.md) — and in the terminal as `pelegrun uart`.

> **A different board, a different console.** The ECW336's notes — the mirrored
> pin order, the TFTP recovery at boot-menu option `2`, and the env that is the
> only copy of the MAC — are in
> [engenius-ecw336-wifi6e-firmware-tools](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools).

See [`../SAFETY.md`](../SAFETY.md) and the field guide's
[cross-flash walkthrough](https://github.com/ParkWardRR/engenius-field-guide/blob/main/crossflash-ews377apv3-walkthrough.md)
for the full hardware procedure and evidence checklist.
