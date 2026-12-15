# UART on Senao `ap-hk07` (EWS377AP v3 · EWS377-FIT · ECW230v3)

Pelegrún exists so you don't have to do this. The dual A/B slot layout means a
network flash can't brick a unit, and `pelegrun plan` prints the four-rung ladder
whose first two rungs need no console at all:

```
1. network flash        no UART — a bad image never bricks a dual-slot unit
2. network env-repair   no UART — append-only fw_setenv on a verified env
3. UART env-repair      gated: restore your saved printenv backup
4. UART TFTP re-flash   truly dead board — pull it back over the wire
```

Rungs 3 and 4 are this page. So is the ECW cloud firmware family, which has no
usable shell at all, so every env change there starts at the header on the PCB.

`pelegrun uart` prints the short form in the terminal. Everything below was
measured on bench hardware; where a claim rests on a single observation rather
than a rule, it says so.

---

## 1. Hookup

| | |
|---|---|
| adapter | 3.3 V USB-TTL. **Not 5 V** — 5 V on this header can damage the SoC UART. |
| line | 115200 8N1, no flow control |
| device | `ttyMSM0`, DT node `serial@78b3000` |
| wiring | GND ↔ GND · adapter **RX** ← board **TX** · adapter **TX** → board **RX** |
| VCC | **leave it open.** These are PoE-powered; the adapter's 3.3 V rail has nothing to do and everything to break. |

### Console headers, per board

| board | header | notes |
|---|---|---|
| **EWS377-FIT** (`ap-hk07`) | 4 pads `V G T R`; silkscreen **arrow marks the `V` end** | `G`→GND, `T`→adapter RX, `R`→adapter TX, `V` open. The arrow is the only orientation mark — the connector shape tells you nothing. |
| **EWS377AP v3** (`ap-hk07`) | `J2 UART`, pads `V G T R`, bottom-centre near `U9`/`U16`/`U17` | Same wiring. **`UART_BT` sits immediately beside it** — that one is Bluetooth and gives you nothing. On a board you haven't opened before it is the decoy you will try first. |
| ECW336 (`ap-hk01-c6`) | 4 pads, **mirrored relative to the FIT** | Different board, [different tool](https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools). A FIT harness moved there in the same orientation wires RX and TX to GND and VCC. |

### Finding the pads without risking the board

Probing is non-destructive **if you only listen**:

1. Connect GND only.
2. Put the adapter's RX on a candidate pad.
3. Power-cycle and watch for bytes.

Any powered IPQ807x prints a bootloader banner within ~10 s of power-on, so one
power cycle settles each candidate. Connect TX only once legible text appears.

---

## 2. Prove the link before you believe the silence

Four checks, none of which touch the unit. Each has cost a real session.

**`rx` near zero while `tx` climbs ⇒ wiring, not hardware.** Measured once as
`rx 1 B` against `tx 800 B` across a full reboot cycle: 400 menu keystrokes went
out, one byte came back, and the AP booted normally throughout — so neither wire
was actually connected. An adapter that reports *attached* says nothing about the
three jumpers at the AP end. Flipping that connector end-for-end brought the
console up at once.

**A byte rate above ~11.5 KB/s is impossible at 115200 8N1 ⇒ your capture is
lying, not the device.** A wedged recorder replaying a stale buffer produced a
thoroughly convincing init-respawn loop at 490 KB/s — 42× line rate — on an AP
that was not even powered, and emitted 256 junk segments (257 MB) in about 12
minutes. Two cheap corroborations: no banner in the power-on window, and the
flood continued after power was cut.

**A climbing `rx` only proves the board's TX.** Send a bare CR and require a
prompt or a login banner back before you trust your own TX.

**Run exactly one reader on the tty.** Two readers split the byte stream and
neither copy is a valid log — and it *looks* like a loose wire: captures come
back ~25 % complete with 16–24 byte dropouts, while the printable-byte ratio
still reads 100 % because dropped bytes vanish rather than corrupt. `lsof` misses
the character device; enumerate real FD holders through `/proc/*/fd`.

And the inverse error: **`carrier = 0` plus a silent console is ambiguous.** It is
equally consistent with "unpowered" and with "powered, cable loose, console
unwired". Get one positive signal — a DHCP lease, an HTTP response, a current
draw you trust — before declaring hardware dead.

---

## 3. Which board am I looking at?

**The prompt belongs to the u-boot generation, not to the board.** An
EWS377AP-FIT printed `IPQ807x# ` 44 times on the bench and `(IPQ) #` not once.
Older notes quoting `(IPQ) #` describe u-boot 2.0.0, which actually prompts `=>`.
Do not use the prompt to tell an `ap-hk07` board from an `ap-hk01-c6` one, and do
not write expect patterns that assume either string identifies hardware.

Use instead, in order of reliability:

| signal | ap-hk07 trio | ECW336 |
|---|---|---|
| u-boot banner | `2016.01-EWS377AP-FIT …` / `…-ECW230 …` | `2016.01-ECW336 …` |
| `Platform Name:` | `ap-hk07` | `ap-hk01-c6` |
| DTB `compatible` | `qcom,ipq8074-ap-hk07` | `qcom,ipq8074-ap-hk01-c6` |
| `hw_id` | `0101012B` (FIT) | `01010123` |
| DT `model` string | `IPQ8074/AP-HK07` | `IPQ8074/AP-HK07` — **worthless**, identical |
| `machid` | `0x8010006` | `0x8010006` — identical |

A **config slot name is not a board identity** either: both vendors ship the same
~25 QSDK reference slots, so an image carrying `config@hk07` proves nothing about
the hardware in front of you. `quarry` reports the slots; the DTB reports the
board.

For the silicon rather than the board, match `qcom,msm-id`: `0x156`/`0x185` is
the IPQ8072A hk07-class part, `0x158`/`0x188` is a different IPQ807x SKU.

---

## 4. Interrupting the boot

| bootloader | interrupt | window |
|---|---|---|
| `2016.01 V2.1.0` (FIT, ECW230) | numbered menu — **`4` then CR** | `bootdelay=2`, ~2 s; a bare `4` with no CR does not select the item |
| `2.0.0` (earlier EWS377AP v3) | `=>` prompt after "press a key" | ~5 s |

On the numbered menu, **`9` TFTP-writes the bootloader** and **`e` erases the
environment**, both one keystroke from `4`. There is no recovery from a bad
bootloader write, and on units where u-boot reports the ART MAC copy invalid an
env erase is permanent identity loss. Treat both as keys that are not on the
keyboard.

Capture the banner in Phase 0 and you will know which generation you are about to
meet before you have to press anything.

---

## 5. A first session, in order

The goal of a first session is a map, not a change. Gather; do not modify.

### Phase 0 — passive boot capture, no keypress

- u-boot banner and version string, `Platform Name:`
- `machid`, `soc_hw_version`
- DRAM and NAND probe lines (chip ID, size, erase block)
- the partition table u-boot prints
- the kernel's `Creating N MTD partitions` lines — **the real MTD map**, which the
  DTS omits
- whether it reaches a login, and any recovery hints it offers

### Phase 1 — the u-boot console, read-only

```
printenv                 # capture ALL of it — this is the backup you restore from
bdinfo
echo $machid
echo $soc_hw_version
nand info
mtdparts
help | sort              # which recovery verbs this build actually has
```

**Do not** run `env default -a`, `saveenv`, `nand erase` or `nand write` on a
gathering pass.

### Phase 2 — the OS, if a shell is reachable

The stock FIT console is password-protected and the documented `admin` was
rejected on the bench; the ECW cloud builds refuse every account at the account
level. If you do get in, stay read-only:

```
cat /proc/mtd                                   # names + index + size: the single most useful artifact
ls -R /proc/boot_info
fw_printenv                                     # cross-check the u-boot env
ubinfo -a
cat /sys/firmware/devicetree/base/model
dmesg | grep -iE 'mtd|nand|ubi|partition|qcn|art'
```

If there is no shell, Phases 0 and 1 already gave you the map. Don't force it.

### Reading NAND over u-boot: chunk it

On the 512 MiB FIT units `fdtcontroladdr` sits inside the obvious load region, so
a whole-partition `nand read` to the usual address corrupts the running control
FDT mid-read. Read in chunks of **32 MiB or less to `0x44000000`** and reassemble
on the host.

### Deliverables, and how to hold them

Keep the full console log, the `printenv` dump, `/proc/mtd`, and a photo of the
header. Then treat all of it as secret: a printenv carries the MAC and serial,
and that pair is a **credential** — the controller pre-shared key derives from
it. Run captures through `pelegrun redact` before they go anywhere, and feed them
to `pelegrun envcheck` rather than reading them by eye.

---

## 6. Two things that are easy to get backwards

**Booting is not installing.** A `bootm` out of an image in RAM is reversible by a
power cycle. A `nand write` is not. If the question is "does this image run on
this board", RAM answers it.

**Assume no TFTP recovery until you have proven it.** The ap-hk07 units on the
bench never offered a working TFTP recovery path; the ECW336 does, at boot-menu
option `2`. Do not take an action whose only undo is a network feature you have
not tested on the unit in front of you.

---

## 7. Related

- `pelegrun uart` — this page, short form, in the terminal
- `pelegrun plan` — the safety ladder, and why rungs 1–2 beat a console
- `pelegrun redact` — scrub a capture before it leaves the bench
- [`SAFETY.md`](../SAFETY.md) — the irreversible list
- The ECW336 (`ap-hk01-c6`, Wi-Fi 6E) has its own tool with the same notes aimed
  at that board:
  <https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools>
