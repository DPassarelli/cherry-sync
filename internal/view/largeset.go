// largeset.go renders the gate that stands in for the picker when a comparison
// turns up more changes than csync is built to review. It occupies the row the
// picker's prompt would have filled, states the size of the change set and the
// limit, and offers the only two answers there are: take the whole set, or take
// none of it.

package view

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dpassarelli/cherry-sync/internal/compare"
)

// LargeSetLimit is the number of changes past which csync stops offering a choice
// and offers an escape hatch instead (#61). Reviewing a list this long a row at a
// time is not something anyone does, and rendering it makes the picker sluggish to
// scroll, so beyond this point the list is not worth drawing at all. The number is
// a judgement about what a person will actually read, not a performance ceiling —
// it is deliberately well below where the picker starts to struggle.
const LargeSetLimit = 200

// largeSetHint names the only two keys the gate answers to, in the picker's own
// hint format so the two read as parts of the same program. The keys are emphasized
// and the count stated because enter commits to the whole set, and a reader who
// skims past the way forward may not realize one exists.
func largeSetHint(total int) []detailSegment {
	return []detailSegment{
		{text: "enter", emphasized: true},
		{text: " to sync all " + groupDigits(total) + detailSeparator},
		{text: "ctrl-c", emphasized: true},
		{text: " to cancel"},
	}
}

// largeSetWarning returns the gate's message as two sentences: the change set that
// was found, tallied by action, and the limit that keeps it out of the picker. The
// count is stated because enter commits to all of it, and the limit is framed around
// the change set because csync compares large trees well; it is only picking from a
// long list of changes that it declines to offer.
func largeSetWarning(actions []compare.Action) []string {
	return []string{
		fmt.Sprintf("%s changes found (%s).", groupDigits(len(actions)), countVerbs(verbTally(actions))),
		fmt.Sprintf("That's too many to pick one at a time; csync only lists up to %d.", LargeSetLimit),
	}
}

// largeSetModel is the gate itself: a frame that waits for one of two keys and
// records which arrived, plus the change set it describes and the terminal width it
// wraps its warning to (0 until the first WindowSizeMsg).
type largeSetModel struct {
	actions []compare.Action
	proceed bool
	width   int
}

// Init starts nothing. The gate has no animation and no work to launch — it exists
// only to wait for a keypress.
func (m largeSetModel) Init() tea.Cmd { return nil }

// Update ends the gate on either of the two keys it advertises and ignores every
// other. Nothing else may end it: syncing a set this large is the decision the
// warning exists to slow down, so a stray keypress must not be able to make it.
func (m largeSetModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	size, resized := msg.(tea.WindowSizeMsg)
	if resized {
		m.width = size.Width
		return m, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "enter":
		m.proceed = true
		return m, tea.Quit
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

// largeSetLines lays the warning out for a terminal of the given width, starting
// each sentence on a row of its own and returning each row already prefixed: the
// "! " marker on the first and a two-space hanging indent on every other, so the
// text stays in one column under the marker. Wrapping is this gate's own problem to solve rather than the
// terminal's — Bubble Tea truncates each line of a frame to the terminal width
// instead of letting it wrap, so an unwrapped warning simply loses its tail on an
// 80-column screen. A non-positive width is the terminal size before the first
// WindowSizeMsg; there is nothing to wrap to yet, so each sentence is returned whole.
// Returned unstyled so a test can measure it without a terminal.
func largeSetLines(warning []string, width int) []string {
	var out []string
	for _, sentence := range warning {
		if width > len(warnMarker) {
			sentence = lipgloss.NewStyle().Width(width - len(warnMarker)).Render(sentence)
		}
		for _, line := range strings.Split(sentence, "\n") {
			prefix := warnIndent
			if len(out) == 0 {
				prefix = warnMarker
			}
			out = append(out, prefix+strings.TrimRight(line, " "))
		}
	}
	return out
}

// warnMarker leads the warning, taking the place of the picker's "? " prompt because
// this states something rather than asking it. warnIndent is the same width, and
// holds wrapped rows in the marker's text column. hintIndent matches the picker's
// own key-hint indent, so the two programs' directions sit in the same place.
const (
	warnMarker = "! "
	warnIndent = "  "
	hintIndent = "   "
)

// View draws the warning in the slot the picker's prompt would have occupied,
// mirroring its shape: a leading blank line, the marked statement, then dimmed
// directions. Only the count is bold, since it is what enter commits to; the limit
// after it is context. The keys stay bold within the dimmed directions so the way
// forward isn't lost under the warning. The frame is returned unchanged when the
// gate ends, which leaves it on screen — nothing draws over it, and an answered
// warning belongs in the scrollback above whatever happens next.
func (m largeSetModel) View() string {
	bold := lipgloss.NewStyle().Bold(true)
	dim := lipgloss.NewStyle().Faint(true)
	marker := bold.Foreground(lipgloss.Color("1"))

	warning := largeSetWarning(m.actions)
	countRows := len(largeSetLines(warning[:1], m.width))

	out := []string{""}
	for i, line := range largeSetLines(warning, m.width) {
		prefix, text := line[:len(warnMarker)], line[len(warnMarker):]
		if i == 0 {
			prefix = marker.Render(strings.TrimRight(warnMarker, " ")) + " "
		}
		if i < countRows {
			text = bold.Render(text)
		}
		out = append(out, prefix+text)
	}
	hint := hintIndent
	for _, s := range largeSetHint(len(m.actions)) {
		if s.emphasized {
			hint += bold.Render(s.text)
			continue
		}
		hint += dim.Render(s.text)
	}
	out = append(out, hint, "")

	return strings.Join(out, "\n")
}

// RunLargeSetGate shows the large-set warning for actions and reports whether the
// user chose to sync the whole set anyway. It drives a Bubble Tea program and so needs a terminal;
// main calls it only on an interactive run, where it stands in for the picker.
func RunLargeSetGate(actions []compare.Action) (bool, error) {
	final, err := tea.NewProgram(largeSetModel{actions: actions}).Run()
	if err != nil {
		return false, err
	}
	done, ok := final.(largeSetModel)
	if !ok {
		return false, nil
	}
	return done.proceed, nil
}
