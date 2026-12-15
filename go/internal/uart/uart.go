// Package uart carries what the bench taught us about getting a serial console
// on a Senao ap-hk07 access point — the EWS377AP v3, EWS377-FIT and ECW230v3 —
// and about not believing a console that is lying to you.
//
// Pelegrún's whole point is that you usually do not need this: a dual A/B slot
// means a network flash can't brick the unit, and `pelegrun plan` prints the
// ladder that keeps you off the soldering mat. But when a unit does go dark, or
// when the firmware family has no usable shell, UART is the lifeline — and the
// mistakes it punishes are the kind you make once per career.
//
// Everything here was measured on bench hardware. Where a claim rests on a
// single observation rather than a rule, it says so.
package uart

import (
	"fmt"
	"strings"
)

// Note is one piece of guidance: what it is, then why you care.
type Note struct {
	Head string
	Body string
}

// Hookup is the adapter and the wiring.
var Hookup = []Note{
	{
		"3.3 V USB-TTL adapter, 115200 8N1",
		"The SoC console is `ttyMSM0` at `serial@78b3000`. Set the adapter to 3.3 V — 5 V on " +
			"this header can damage the SoC's UART. Confirm the rate from a legible boot banner.",
	},
	{
		"GND to GND, adapter RX to board TX, adapter TX to board RX",
		"And do NOT wire VCC. These are PoE-powered; the adapter's 3.3 V rail has nothing to " +
			"do and everything to break.",
	},
	{
		"Probing for the pads is safe if you only listen",
		"Connect GND, put adapter RX on a candidate pad, power-cycle, and watch for bytes. Any " +
			"powered IPQ807x prints a bootloader banner within ~10 s, so one power cycle settles " +
			"each candidate. Connect TX only once legible text appears.",
	},
	{
		"Re-read the silkscreen every time you change model",
		"The pin order is per board. The ECW336 (ap-hk01-c6) is mirrored relative to the " +
			"EWS377-FIT, so a harness moved between them in the same orientation wires RX and TX " +
			"to GND and VCC.",
	},
}

// Pinout is the per-board console header. Owning two of these boards is exactly
// how a harness ends up on the wrong pins.
var Pinout = []Note{
	{
		"EWS377-FIT (ap-hk07): 4 pads `V G T R`, arrow marks `V`",
		"`G`->GND, `T`->adapter RX, `R`->adapter TX, leave `V` open. The silkscreen arrow is " +
			"the only orientation mark; the connector shape tells you nothing.",
	},
	{
		"EWS377AP v3 (ap-hk07): header `J2 UART`, bottom-centre near `U9`/`U16`/`U17`",
		"Same `V G T R` order and the same wiring. The `UART_BT` header immediately beside it " +
			"is Bluetooth and gives you nothing — on a board you have not opened before, that is " +
			"the decoy you will try first.",
	},
	{
		"ECW336 (ap-hk01-c6): 4 pads, mirrored relative to the FIT",
		"Different board, different tool: " +
			"https://github.com/ParkWardRR/engenius-ecw336-wifi6e-firmware-tools",
	},
}

// Proof separates a wiring fault, a lying capture tool and a dead board without
// touching the unit. Each of these has cost a real session.
var Proof = []Note{
	{
		"`rx` near zero while `tx` climbs means wiring, not hardware",
		"Measured once as `rx 1 B` against `tx 800 B` across a full reboot cycle: 400 menu keys " +
			"went out, one byte came back, and the AP booted normally throughout — so neither " +
			"wire was connected. An adapter that reports `attached` says nothing about the three " +
			"jumpers at the AP end. Flipping the connector end-for-end brought it up at once.",
	},
	{
		"A byte rate above ~11.5 KB/s is impossible at 115200 8N1",
		"If a capture shows more, the capture path is lying, not the device. A wedged recorder " +
			"replaying a stale buffer produced a convincing init-respawn loop at 490 KB/s — 42x " +
			"line rate — on an AP that was not even powered, and emitted 256 junk segments " +
			"(257 MB) in about 12 minutes. Do the arithmetic before you believe a log.",
	},
	{
		"A climbing `rx` only proves the board's TX",
		"Send a bare CR and require a prompt or a login banner back before you trust your own TX.",
	},
	{
		"Run exactly one reader on the tty",
		"Two readers split the byte stream and neither copy is a valid log — and it looks like a " +
			"loose wire: captures come back ~25 % complete with 16-24 byte dropouts, while the " +
			"printable-byte ratio still reads 100 % because dropped bytes vanish rather than " +
			"corrupt. `lsof` misses the character device; enumerate real FD holders through " +
			"/proc/*/fd.",
	},
	{
		"`carrier = 0` plus a silent console is ambiguous",
		"It is equally consistent with \"unpowered\" and with \"powered, cable loose, console " +
			"unwired\". Get one positive signal — a DHCP lease, an HTTP response, a current draw " +
			"you trust — before declaring hardware dead.",
	},
}

// Identity is the correction that costs the most when you don't have it: the
// prompt is a property of the bootloader build, not of the board.
var Identity = []Note{
	{
		"The prompt belongs to the u-boot generation, not to the board",
		"An EWS377AP-FIT printed `IPQ807x# ` 44 times on the bench and `(IPQ) #` not once. Older " +
			"notes quoting `(IPQ) #` describe u-boot 2.0.0, which actually prompts `=>`. Do not " +
			"use the prompt to tell an ap-hk07 board from an ap-hk01-c6 one, and do not write " +
			"expect patterns that assume either string identifies hardware.",
	},
	{
		"Identify from the banner or `Platform Name:`",
		"`2016.01-EWS377AP-FIT` / `-ECW230` versus `2016.01-ECW336`, and `Platform Name: " +
			"ap-hk07` versus `ap-hk01-c6`. In the OS, read the DTB's `compatible`.",
	},
	{
		"The DT `model` string and `machid` do not separate these boards",
		"`model` reads `IPQ8074/AP-HK07` on both, and both report `machid=0x8010006`. They do " +
			"differ in `hw_id`: `0101012B` on the FIT, `01010123` on the ECW336. For the silicon " +
			"class, match `qcom,msm-id`: `0x156`/`0x185` is the IPQ8072A hk07-class part, " +
			"`0x158`/`0x188` is a different IPQ807x SKU.",
	},
	{
		"A config slot name is not a board identity either",
		"Both vendors ship the same ~25 QSDK reference slots, so an image carrying `config@hk07` " +
			"proves nothing about the hardware in front of you. `quarry` reports slots; the DTB " +
			"reports the board.",
	},
}

// Menu is the boot interrupt, per bootloader generation.
var Menu = []Note{
	{
		"2016.01 V2.1.0 (FIT, ECW230): a numbered menu — `4` then CR",
		"`bootdelay=2`, so the window is about 2 s, and a bare `4` with no CR does not select " +
			"the item.",
	},
	{
		"u-boot 2.0.0 (earlier EWS377AP v3): `=>` after a 5 s \"press a key\"",
		"Different generation, different interrupt. Capture the banner first and you will know " +
			"which one you are about to meet.",
	},
	{
		"`9` TFTP-writes the bootloader; `e` erases the environment",
		"Both sit one keystroke from `4`. There is no recovery from a bad bootloader write, and " +
			"on units where u-boot reports the ART MAC copy invalid, erasing the env is permanent " +
			"identity loss. Treat them as keys that are not on the keyboard.",
	},
}

// Phases is a first session, in order: gather, do not modify.
var Phases = []Note{
	{
		"Phase 0 - passive boot capture, no keypress",
		"Let it boot untouched with the capture running. You want the u-boot banner and version, " +
			"`Platform Name:`, `machid`, `soc_hw_version`, the DRAM/NAND probe lines, the " +
			"partition table u-boot prints, and the kernel's `Creating N MTD partitions` lines — " +
			"that last one is the real MTD map, which the DTS omits.",
	},
	{
		"Phase 1 - the u-boot console, read-only",
		"`printenv` (capture ALL of it — this is the backup you restore from), `bdinfo`, " +
			"`echo $machid`, `echo $soc_hw_version`, `nand info`, `mtdparts`, and `help | sort` to " +
			"see which recovery verbs this build actually has. Do NOT run `env default -a`, " +
			"`saveenv`, `nand erase` or `nand write` on a gathering pass.",
	},
	{
		"Phase 2 - the OS, if a shell is reachable",
		"Stay read-only: `cat /proc/mtd` (names + index + size: the single most useful " +
			"artifact), `ls -R /proc/boot_info`, `fw_printenv`, `ubinfo -a`, " +
			"`cat /sys/firmware/devicetree/base/model`, and " +
			"`dmesg | grep -iE 'mtd|nand|ubi|partition|qcn|art'`. The stock FIT console is " +
			"password-protected and the documented `admin` was rejected on the bench; the ECW " +
			"cloud builds refuse every account. If there is no shell, Phases 0 and 1 already gave " +
			"you the map.",
	},
	{
		"Reading NAND over u-boot: use chunks, and mind the FDT",
		"On the 512 MiB FIT units `fdtcontroladdr` sits inside the obvious load region, so a " +
			"whole-partition `nand read` to the usual address corrupts the running control FDT " +
			"mid-read. Read in chunks of 32 MiB or less to 0x44000000 and reassemble on the host.",
	},
	{
		"Keep the deliverables, and treat them as secrets",
		"The full log, the `printenv` dump, `/proc/mtd`, and a photo of the header. A printenv " +
			"carries the MAC and serial, and that pair is a credential — the controller " +
			"pre-shared key derives from it. Run captures through `pelegrun redact` before they " +
			"go anywhere, and feed them to `pelegrun envcheck` rather than reading them by eye.",
	},
}

// Ladder is the reason most of this page should stay unused.
var Ladder = []Note{
	{
		"Try the network first — that is what this tool is for",
		"Dual A/B slots mean a bad image never bricks: `pelegrun plan` prints the four-rung " +
			"ladder, and rungs 1-2 (network flash, network env-repair) need no console at all.",
	},
	{
		"Booting is not installing",
		"A `bootm` out of an image in RAM is reversible by a power cycle. A `nand write` is not. " +
			"If the question is \"does this image run on this board\", RAM answers it.",
	},
	{
		"Assume no TFTP recovery until you have proven it",
		"The ap-hk07 units on the bench never offered a working TFTP recovery path — the ECW336 " +
			"does, at boot-menu option `2`. Do not take an action whose only undo is a network " +
			"feature you have not tested on the unit in front of you.",
	},
}

// Render returns the whole guide as `pelegrun uart` prints it.
func Render() string {
	var b strings.Builder
	b.WriteString("\nUART on Senao ap-hk07 (EWS377AP v3 · EWS377-FIT · ECW230v3)\n" +
		"You usually don't need it — see `pelegrun plan`. When you do, this is the bench's\n" +
		"accumulated scar tissue.\n")
	for _, s := range []struct {
		title string
		notes []Note
	}{
		{"Before you open the case", Ladder},
		{"Hookup", Hookup},
		{"Console headers", Pinout},
		{"Prove the link before you believe the silence", Proof},
		{"Which board am I looking at?", Identity},
		{"Interrupting the boot", Menu},
		{"A first session, in order", Phases},
	} {
		b.WriteString(Section(s.title, s.notes))
	}
	b.WriteString("\nFull write-up: docs/UART.md\n")
	return b.String()
}

// Section renders one titled group of notes.
func Section(title string, notes []Note) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n%s\n%s\n", title, strings.Repeat("-", len([]rune(title))))
	for _, n := range notes {
		fmt.Fprintf(&b, "\n* %s\n", n.Head)
		for _, line := range Wrap(n.Body, 76) {
			fmt.Fprintf(&b, "    %s\n", line)
		}
	}
	return b.String()
}

// Wrap is a greedy word wrap, so the notes read the same in any terminal.
func Wrap(s string, width int) []string {
	var lines []string
	var cur string
	for _, w := range strings.Fields(s) {
		if cur != "" && len([]rune(cur))+1+len([]rune(w)) > width {
			lines = append(lines, cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += w
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}
