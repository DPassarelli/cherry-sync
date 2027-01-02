package view

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dpassarelli/cherry-sync/internal/compare"
)

// applyGateKey sends one keypress to the gate model and returns both the updated
// model and whatever command it issued, since the gate's whole behaviour is a
// decision plus a quit.
func applyGateKey(m largeSetModel, key tea.KeyMsg) (largeSetModel, tea.Cmd) {
	updated, cmd := m.Update(key)
	return updated.(largeSetModel), cmd
}

// largeSetActions builds a change set holding n actions of each verb given, in
// the order given, so a test can state the mix it needs in one line.
func largeSetActions(counts ...verbCount) []compare.Action {
	var out []compare.Action
	for _, c := range counts {
		for i := range c.n {
			out = append(out, compare.Action{Verb: c.verb, Path: fmt.Sprintf("%s-%d", c.verb, i)})
		}
	}
	return out
}

// verbCount is one verb and how many actions largeSetActions should give it.
type verbCount struct {
	verb string
	n    int
}

// Behavior: the warning states the change set csync found, tallied by action most
// frequent first, and then the limit that keeps it out of the picker, each as its
// own sentence. The count is what the user is about to commit to with enter.
func TestLargeSetWarning(t *testing.T) {
	actions := largeSetActions(verbCount{"delete", 34}, verbCount{"update", 900}, verbCount{"create", 300})

	got := largeSetWarning(actions)

	want := []string{
		"1,234 changes found (900 update · 300 create · 34 delete).",
		"That's too many to pick one at a time; csync only lists up to 200.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("largeSetWarning() = %q, want %q", got, want)
	}
}

// Behavior: a set whose changes all share one action still states that action's
// count, so the tally reads the same way whatever the mix.
func TestLargeSetWarningSingleVerb(t *testing.T) {
	got := largeSetWarning(largeSetActions(verbCount{"update", 250}))[0]

	want := "250 changes found (250 update)."
	if got != want {
		t.Errorf("first sentence = %q, want %q", got, want)
	}
}

// TestLargeSetWarningTracksTheLimit guards against the two drifting apart: change
// LargeSetLimit and the sentence must follow, or the warning states a boundary
// csync no longer enforces.
func TestLargeSetWarningTracksTheLimit(t *testing.T) {
	limitSentence := largeSetWarning(largeSetActions(verbCount{"update", 250}))[1]
	if !strings.Contains(limitSentence, "200") {
		t.Fatalf("this test is stale: it assumes LargeSetLimit is 200, but the warning reads %q", limitSentence)
	}
	if LargeSetLimit != 200 {
		t.Errorf("LargeSetLimit = %d, but the warning still says 200", LargeSetLimit)
	}
}

// Behavior: the hint names how many changes enter would sync, since enter commits to
// all of them.
func TestLargeSetHint(t *testing.T) {
	segments := largeSetHint(1234)

	var plain strings.Builder
	for _, s := range segments {
		plain.WriteString(s.text)
	}
	got := plain.String()

	want := "enter to sync all 1,234 · ctrl-c to cancel"
	if got != want {
		t.Errorf("hint text = %q, want %q", got, want)
	}
}

// TestGateEnterProceeds pins the one way forward: enter accepts the whole set and
// ends the gate.
func TestGateEnterProceeds(t *testing.T) {
	m, cmd := applyGateKey(largeSetModel{}, tea.KeyMsg{Type: tea.KeyEnter})

	if !m.proceed {
		t.Error("proceed = false after enter, want true")
	}
	if !isQuit(cmd) {
		t.Error("enter did not end the gate")
	}
}

// TestGateCtrlCCancels pins the other: ctrl-c ends the gate without proceeding, so
// main treats it as a cancelled run.
func TestGateCtrlCCancels(t *testing.T) {
	m, cmd := applyGateKey(largeSetModel{}, tea.KeyMsg{Type: tea.KeyCtrlC})

	if m.proceed {
		t.Error("proceed = true after ctrl-c, want false")
	}
	if !isQuit(cmd) {
		t.Error("ctrl-c did not end the gate")
	}
}

// TestGateIgnoresEverythingElse keeps the gate deliberate. Syncing a set this large
// is exactly what the warning exists to make the user think about, so no key but
// the two it advertises may end it — least of all the picker's own 'a' and space.
func TestGateIgnoresEverythingElse(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		runeKey('a'),
		runeKey('q'),
		runeKey('y'),
		{Type: tea.KeySpace},
		{Type: tea.KeyEsc},
		{Type: tea.KeyDown},
	} {
		m, cmd := applyGateKey(largeSetModel{}, key)
		if m.proceed {
			t.Errorf("%q set proceed = true", key.String())
		}
		if isQuit(cmd) {
			t.Errorf("%q ended the gate; only enter and ctrl-c may", key.String())
		}
	}
}

// testWarning is a representative warning for the layout tests, which care about
// how the sentences are laid out rather than what they say.
var testWarning = largeSetWarning(largeSetActions(verbCount{"update", 900}, verbCount{"create", 300}, verbCount{"delete", 34}))

// TestGateViewShowsBothLines checks the gate leaves its warning on screen. Unlike
// the spinner, which erases itself so the picker can draw in the row it vacated,
// nothing follows the gate — so the frame it drew is what the user is left looking
// at, and both the warning and the keys that answer it have to be in it.
func TestGateViewShowsBothLines(t *testing.T) {
	m := largeSetModel{actions: largeSetActions(verbCount{"update", 900}, verbCount{"create", 300}, verbCount{"delete", 34})}

	got := m.View()

	for _, sentence := range testWarning {
		if !strings.Contains(got, sentence) {
			t.Errorf("View() = %q, want it to contain %q", got, sentence)
		}
	}
	if !strings.Contains(got, "enter") || !strings.Contains(got, "ctrl-c") {
		t.Errorf("View() = %q, want it to name both keys", got)
	}
}

// Behavior: each sentence of the warning starts its own row, under the marker's text
// column, so the limit reads as a separate statement from the count.
func TestGateStartsEachSentenceOnItsOwnRow(t *testing.T) {
	got := largeSetLines(testWarning, 200)

	want := []string{warnMarker + testWarning[0], warnIndent + testWarning[1]}
	if !slices.Equal(got, want) {
		t.Errorf("largeSetLines() = %q, want %q", got, want)
	}
}

// TestGateWrapsToTerminalWidth is the test a real terminal forced: Bubble Tea
// truncates every frame line to the terminal width rather than wrapping it, so an
// unwrapped warning loses its tail on an 80-column screen — the half that names the
// limitation. Each line the gate emits must fit.
func TestGateWrapsToTerminalWidth(t *testing.T) {
	for _, width := range []int{40, 60, 80, 100} {
		for _, line := range largeSetLines(testWarning, width) {
			if lipgloss.Width(line) > width {
				t.Errorf("at width %d, line %q occupies %d cells", width, line, lipgloss.Width(line))
			}
		}
	}
}

// TestGateWrapKeepsEveryWord checks the wrapping drops nothing: the warning is a
// statement about what csync will not do, and a wrap that swallowed a clause would
// leave a sentence that still reads as English but no longer says it.
func TestGateWrapKeepsEveryWord(t *testing.T) {
	joined := strings.Join(strings.Fields(strings.Join(largeSetLines(testWarning, 40), " ")), " ")
	for _, word := range strings.Fields(strings.Join(testWarning, " ")) {
		if !strings.Contains(joined, word) {
			t.Errorf("wrapping at width 40 lost %q; got %q", word, joined)
		}
	}
}

// TestGateUnknownWidthStillRenders covers the frame Bubble Tea may ask for before
// the first WindowSizeMsg arrives, when the gate has no width to wrap to.
func TestGateUnknownWidthStillRenders(t *testing.T) {
	got := largeSetLines(testWarning, 0)

	want := []string{warnMarker + testWarning[0], warnIndent + testWarning[1]}
	if !slices.Equal(got, want) {
		t.Errorf("largeSetLines(0) = %q, want the unwrapped warning %q", got, want)
	}
}

// TestGateLearnsTerminalWidth checks the gate takes the width Bubble Tea hands it,
// which is the only way it can know what to wrap to.
func TestGateLearnsTerminalWidth(t *testing.T) {
	updated, _ := largeSetModel{}.Update(tea.WindowSizeMsg{Width: 72, Height: 24})

	m, ok := updated.(largeSetModel)
	if !ok {
		t.Fatalf("Update returned %T, want largeSetModel", updated)
	}
	if m.width != 72 {
		t.Errorf("width = %d, want 72", m.width)
	}
}
