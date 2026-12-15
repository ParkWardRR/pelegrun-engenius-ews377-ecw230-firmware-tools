package mews

import (
	"errors"
	"strings"
	"testing"
)

// A real EWS377-FIT /proc/mtd, booted from FW1. ART lands on mtd12 here, and on
// mtd11 on an EWS377AP v3, which is why nothing may resolve by index.
const fitProcMtdFW1 = `dev:    size   erasesize  name
mtd0: 00100000 00020000 "0:SBL1"
mtd1: 00100000 00020000 "0:MIBIB"
mtd2: 00300000 00020000 "0:QSEE"
mtd3: 00080000 00020000 "0:DEVCFG"
mtd4: 00080000 00020000 "0:APDP"
mtd5: 00080000 00020000 "0:RPM"
mtd6: 00080000 00020000 "0:CDT"
mtd7: 00080000 00020000 "0:APPSBLENV"
mtd8: 006a0000 00020000 "0:APPSBL"
mtd9: 00060000 00020000 "cert"
mtd10: 000a0000 00020000 "userconfig"
mtd11: 00060000 00020000 "crashdump"
mtd12: 00080000 00020000 "0:ART"
mtd13: 06ec0000 00020000 "rootfs"
mtd14: 00900000 00020000 "0:WIFIFW"
mtd15: 06ec0000 00020000 "rootfs_1"
mtd16: 00900000 00020000 "0:WIFIFW_1"
`

// The same unit booted from FW2: the labels swap. `rootfs` is at the FW2 offset
// now and `rootfs_1` points back at FW1. This is the trap the names exist to
// avoid — a plan that remembered an offset would overwrite the running slot.
const fitProcMtdFW2 = `dev:    size   erasesize  name
mtd7: 00080000 00020000 "0:APPSBLENV"
mtd8: 006a0000 00020000 "0:APPSBL"
mtd12: 00080000 00020000 "0:ART"
mtd13: 06ec0000 00020000 "rootfs_1"
mtd15: 06ec0000 00020000 "rootfs"
`

func TestRootfsResolvesTheSpareSlotByName(t *testing.T) {
	running, spare, err := Rootfs(fitProcMtdFW1)
	if err != nil {
		t.Fatalf("Rootfs: %v", err)
	}
	if running.Index != 13 || spare.Index != 15 {
		t.Errorf("booted FW1: running=mtd%d spare=mtd%d, want mtd13/mtd15", running.Index, spare.Index)
	}

	// Booted from the other slot, the same names resolve to the other devices.
	running2, spare2, err := Rootfs(fitProcMtdFW2)
	if err != nil {
		t.Fatalf("Rootfs FW2: %v", err)
	}
	if running2.Index != 15 || spare2.Index != 13 {
		t.Errorf("booted FW2: running=mtd%d spare=mtd%d, want mtd15/mtd13", running2.Index, spare2.Index)
	}
	if running.Index == running2.Index {
		t.Error("the rootfs labels must track the active slot, not a fixed index")
	}
}

func TestRootfsFailsClosedWithoutASpareSlot(t *testing.T) {
	single := "mtd13: 06ec0000 00020000 \"rootfs\"\n"
	if _, _, err := Rootfs(single); !errors.Is(err, ErrNoSpareSlot) {
		t.Errorf("got %v, want ErrNoSpareSlot", err)
	}

	// Mismatched sizes are not a matched A/B pair.
	odd := "mtd13: 06ec0000 00020000 \"rootfs\"\nmtd15: 01000000 00020000 \"rootfs_1\"\n"
	_, _, err := Rootfs(odd)
	if err == nil || !strings.Contains(err.Error(), "sizes differ") {
		t.Errorf("mismatched slot sizes: got %v, want a refusal", err)
	}

	// Duplicate names must not be guessed between.
	dup := "mtd13: 06ec0000 00020000 \"rootfs\"\nmtd14: 06ec0000 00020000 \"rootfs\"\nmtd15: 06ec0000 00020000 \"rootfs_1\"\n"
	if _, _, err := Rootfs(dup); err == nil {
		t.Error("ambiguous rootfs must be refused")
	}
}

// ART is mtd12 on a unit with the cert/userconfig/crashdump extras and mtd11 on
// an EWS377AP v3 — same name, different index. Resolution must follow the name.
func TestArtIndexIsNotAssumed(t *testing.T) {
	arts, err := Resolve(fitProcMtdFW1)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	for _, a := range arts {
		if strings.HasPrefix(a.Name, "art-") {
			if a.Command != "dd if=/dev/mtd12 bs=64k" {
				t.Errorf("ART resolved to %q, want mtd12 on this layout", a.Command)
			}
			return
		}
	}
	t.Error("ART not in the resolved plan")
}
