// Package card is the card that opens an agent on a pull request: the Saved
// Prompts that contain {pr}, the place the agent will start in, and the prompt
// it will start on with the pull request's URL in it.
package card

import (
	"slices"
	"strconv"
	"strings"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Placeholder is replaced by the pull request's URL, here and nowhere else a
// Saved Prompt is used.
const Placeholder = "{pr}"

// Prompt is a Saved Prompt.
type Prompt struct {
	Name string
	Text string
}

// Offered are the prompts that contain the placeholder.
func Offered(rows []Prompt) []Prompt {
	var offered []Prompt
	for _, row := range rows {
		if strings.Contains(row.Text, Placeholder) {
			offered = append(offered, row)
		}
	}
	return offered
}

// Expand is the text an agent starts on.
func Expand(text, url string) string { return strings.ReplaceAll(text, Placeholder, url) }

// Target is the pull request and where the agent will be started for it.
type Target struct {
	Number int
	URL    string
	// Tool is the CLI, Place says where it starts and Group which group the
	// Session joins. Each is one of its Options, which the owner steps.
	Tool, Place, Group string
	// Name is what the owner typed; empty keeps the default.
	Name string
	// Tools, Places and Groups are what each value steps through.
	Tools, Places, Groups []string
}

// SessionName is what the Session is called: what the owner typed, else
// pr-<number>-<prompt name>, one path segment.
func (t Target) SessionName(prompt Prompt) string {
	if t.Name != "" {
		return t.Name
	}
	name := strings.Join(strings.Fields(prompt.Name), "-")
	return "pr-" + strconv.Itoa(t.Number) + "-" + strings.ReplaceAll(name, "/", "-")
}

// Root is what the card reaches beyond the stack.
type Root interface {
	// Paint frames the body in the root's card chrome; InnerWidth is what a
	// body line may spend.
	Paint(title, body string, hints [][2]string) string
	InnerWidth() int
	// Send starts the agent: the prompt picked, and the text it starts on.
	Send(prompt Prompt, text string) tea.Cmd
	Styles() Styles
}

// Styles are the card's colours, from the theme.
type Styles struct {
	Label, Value, Muted, Warn lipgloss.Style
	Selected                  lipgloss.Style
	Marker                    string
}

// Surface is the card on the stack.
type Surface struct {
	target  Target
	root    Root
	gen     int
	prompts []Prompt
	loading bool
	err     string
	cursor  int
	// focus is the field the left and right keys step, or a name being typed.
	focus field
}

type field int

const (
	promptField field = iota
	toolField
	placeField
	groupField
	nameField
	fieldCount
)

// New opens the card on its way to reading the Saved Prompts; Load lands them.
func New(root Root, target Target, gen int) *Surface {
	return &Surface{target: target, root: root, gen: gen, loading: true}
}

func (s *Surface) Gen() int { return s.gen }

// Target is the pull request and place the card was opened on.
func (s *Surface) Target() Target { return s.target }

// Load takes the Saved Prompts read, keeping those with a placeholder.
func (s *Surface) Load(rows []Prompt, err error) {
	s.loading = false
	if err != nil {
		s.err = err.Error()
		return
	}
	s.prompts = Offered(rows)
}

func (s *Surface) step(delta int) {
	if len(s.prompts) > 0 {
		s.cursor = (s.cursor + delta + len(s.prompts)) % len(s.prompts)
	}
}

// stepField moves a field's value through its options, wrapping.
func (s *Surface) stepField(f field, delta int) {
	pick := func(value *string, options []string) {
		if len(options) == 0 {
			return
		}
		i := max(slices.Index(options, *value), 0)
		*value = options[(i+delta+len(options))%len(options)]
	}
	switch f {
	case toolField:
		pick(&s.target.Tool, s.target.Tools)
	case placeField:
		pick(&s.target.Place, s.target.Places)
	case groupField:
		pick(&s.target.Group, s.target.Groups)
	}
}

// editName types into the name; a "/" would make the name two path segments.
func (s *Surface) editName(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyBackspace:
		if r := []rune(s.target.Name); len(r) > 0 {
			s.target.Name = string(r[:len(r)-1])
		}
	case tea.KeySpace:
		s.target.Name += "-"
	case tea.KeyRunes:
		s.target.Name += strings.ReplaceAll(string(msg.Runes), "/", "-")
	}
}

func (s *Surface) send() tea.Cmd {
	if s.cursor >= len(s.prompts) {
		return nil
	}
	prompt := s.prompts[s.cursor]
	return s.root.Send(prompt, Expand(prompt.Text, s.target.URL))
}

func (s *Surface) Key(h surface.Host, msg tea.KeyMsg) (bool, tea.Cmd) {
	switch msg.String() {
	case "esc":
		h.Pop()
		return true, nil
	case "enter":
		return true, s.send()
	case "tab":
		s.focus = (s.focus + 1) % fieldCount
		return true, nil
	case "shift+tab":
		s.focus = (s.focus + fieldCount - 1) % fieldCount
		return true, nil
	case "up":
		s.step(-1)
		return true, nil
	case "down":
		s.step(1)
		return true, nil
	}
	if s.focus == nameField {
		if s.target.Name == "" && s.cursor < len(s.prompts) {
			s.target.Name = s.target.SessionName(s.prompts[s.cursor])
		}
		s.editName(msg)
		return true, nil
	}
	switch msg.String() {
	case "k":
		s.step(-1)
	case "j":
		s.step(1)
	case "left", "h":
		s.stepField(s.focus, -1)
	case "right", "l":
		s.stepField(s.focus, 1)
	}
	return true, nil
}

// Click moves to the prompt a click landed on, and sends on a click on the one
// already under the cursor.
func (s *Surface) Click(_ surface.Host, line int) tea.Cmd {
	// The fields follow the prompts after one blank line: a click on one
	// focuses it and steps it forward; the name only takes focus.
	if f := field(line - len(s.prompts) - 1 + int(toolField)); len(s.prompts) > 0 && f >= toolField && f < fieldCount {
		s.focus = f
		s.stepField(f, 1)
		return nil
	}
	switch {
	case line < 0 || line >= len(s.prompts):
		return nil
	case line != s.cursor:
		s.cursor = line
		return nil
	}
	return s.send()
}

func (s *Surface) Wheel(h surface.Host, arrow tea.KeyMsg) tea.Cmd {
	_, cmd := s.Key(h, arrow)
	return cmd
}

// maxPromptLines keeps a long prompt from pushing the card off the screen.
const maxPromptLines = 8

func (s *Surface) View(surface.Host, string) string {
	st := s.root.Styles()
	width := max(s.root.InnerWidth(), 20)
	title := "Open an agent on #" + strconv.Itoa(s.target.Number)
	var lines []string
	switch {
	case s.loading:
		lines = append(lines, st.Muted.Render("reading saved prompts…"))
	case s.err != "":
		lines = append(lines, st.Warn.Render("could not read saved prompts: "+s.err))
	case len(s.prompts) == 0:
		lines = append(lines,
			st.Warn.Render("No Saved Prompt contains "+Placeholder+"."),
			st.Muted.Render("Add one in Settings › saved prompts, and write "+Placeholder+" where the URL goes."))
	}
	for i, prompt := range s.prompts {
		name := ansi.Truncate(presentation.EscapeControlsInline(prompt.Name), width-4, "…")
		if i == s.cursor {
			lines = append(lines, st.Selected.Render(st.Marker+" "+name))
		} else {
			lines = append(lines, st.Muted.Render("  "+name))
		}
	}
	if len(s.prompts) > 0 {
		prompt := s.prompts[s.cursor]
		field := func(f field, label, value string) string {
			if f == s.focus {
				label = st.Marker + label[:len(label)-1]
				return st.Selected.Render(label) + " " + st.Value.Render(ansi.Truncate(presentation.EscapeControlsInline(value), width-9, "…"))
			}
			return st.Label.Render(label) + " " + st.Value.Render(ansi.Truncate(presentation.EscapeControlsInline(value), width-9, "…"))
		}
		lines = append(lines, "",
			field(toolField, "tool  ", s.target.Tool),
			field(placeField, "place ", s.target.Place),
			field(groupField, "group ", s.target.Group),
			field(nameField, "name  ", s.target.SessionName(prompt)),
			"")
		text := strings.Split(ansi.Wrap(presentation.EscapeControls(Expand(prompt.Text, s.target.URL)), width, ""), "\n")
		if len(text) > maxPromptLines {
			text = append(text[:maxPromptLines-1], "…")
		}
		for _, line := range text {
			lines = append(lines, st.Value.Render(line))
		}
	}
	hints := [][2]string{{"esc", "cancel"}}
	if len(s.prompts) > 0 {
		hints = s.Footer()
	}
	return s.root.Paint(title, strings.Join(lines, "\n"), hints)
}

func (s *Surface) Footer() [][2]string {
	if len(s.prompts) == 0 {
		return [][2]string{{"esc", "cancel"}}
	}
	return [][2]string{{"↵", "send"}, {"↑↓", "choose"}, {"tab", "field"}, {"←→", "change"}, {"esc", "cancel"}}
}

func (s *Surface) Owner() surface.Owner { return surface.Manager }

func (s *Surface) Dismissible() bool { return s.target.Name == "" }

func (s *Surface) Leave(surface.Host) {}
