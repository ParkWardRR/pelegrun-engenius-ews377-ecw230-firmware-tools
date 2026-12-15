package uart

import (
	"strings"
	"testing"
)

// flat collapses the rendered guide to single-spaced text so assertions can
// match phrases regardless of where the wrapper broke a line.
func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestEveryNoteExplainsItself(t *testing.T) {
	groups := map[string][]Note{
		"Ladder": Ladder, "Hookup": Hookup, "Pinout": Pinout,
		"Proof": Proof, "Identity": Identity, "Menu": Menu, "Phases": Phases,
	}
	for name, notes := range groups {
		if len(notes) == 0 {
			t.Errorf("%s is empty", name)
		}
		for _, n := range notes {
			if n.Head == "" {
				t.Errorf("%s: note with no heading", name)
			}
			if len(n.Body) <= len(n.Head) {
				t.Errorf("%s/%q: a heading with no explanation is not a note", name, n.Head)
			}
		}
	}
}

// The prompt correction is the one piece of this that overturns an earlier
// belief, so it has to reach the terminal rather than sit in a comment.
func TestPromptIsNotOfferedAsABoardIdentity(t *testing.T) {
	// Render() wraps bodies to 76 columns, so collapse whitespace before
	// looking for phrases that may straddle a line break.
	out := flat(Render())
	for _, want := range []string{
		"u-boot generation",
		"Platform Name:",
		"ap-hk01-c6",
		"compatible",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Render() missing %q", want)
		}
	}
	if !strings.Contains(out, "`(IPQ) #` not once") {
		t.Error("Render() should say the bench measurement that disproves the prompt-as-board-id claim")
	}
}

func TestWiringRulesAndUnreachableKeysArePrinted(t *testing.T) {
	out := flat(Render())
	for _, want := range []string{
		"115200 8N1",
		"do NOT wire VCC",
		"11.5 KB/s",
		"UART_BT",
		"J2 UART",
		"`9`",
		"`e`",
		"0x44000000", // the chunked-read address, for the 512 MiB FIT units
		"pelegrun redact",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Render() missing %q", want)
		}
	}
}

// The ECW336 moved to its own repo; anyone reaching for a mirrored pinout here
// should be sent there rather than guessing.
func TestForeignBoardPointsAtItsOwnTool(t *testing.T) {
	if !strings.Contains(flat(Render()), "engenius-ecw336-wifi6e-firmware-tools") {
		t.Error("Render() should point ECW336 owners at that board's tool")
	}
}

func TestWrapKeepsEveryWordAndRespectsWidth(t *testing.T) {
	text := "one two three four five six seven eight nine ten eleven twelve"
	lines := Wrap(text, 20)
	for _, l := range lines {
		if len([]rune(l)) > 20 {
			t.Errorf("line over width: %q", l)
		}
	}
	if got := strings.Join(lines, " "); got != text {
		t.Errorf("Wrap lost or reordered words: %q", got)
	}
	if got := Wrap("supercalifragilistic", 5); len(got) != 1 || got[0] != "supercalifragilistic" {
		t.Errorf("a word longer than the width must still be emitted, got %q", got)
	}
}
