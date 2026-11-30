// Package card is the card that opens an agent on a pull request: the Saved
// Prompts that contain {pr}, the place the agent will start in, and the prompt
// it will start on with the pull request's URL in it.
package card

import (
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
	// Session joins.
	Tool, Place, Group string
}

// SessionName is the default name: pr-<number>-<prompt name>, one path
// segment.
func (t Target) SessionName(prompt Prompt) string {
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
}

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
	case "up", "k":
		s.step(-1)
	case "down", "j":
		s.step(1)
	case "enter":
		return true, s.send()
	}
	return true, nil
}

// Click moves to the prompt a click landed on, and sends on a click on the one
// already under the cursor.
func (s *Surface) Click(_ surface.Host, line int) tea.Cmd {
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
		field := func(label, value string) string {
			return st.Label.Render(label) + " " + st.Value.Render(ansi.Truncate(presentation.EscapeControlsInline(value), width-9, "…"))
		}
		lines = append(lines, "",
			field("tool  ", s.target.Tool),
			field("place ", s.target.Place),
			field("group ", s.target.Group),
			field("name  ", s.target.SessionName(prompt)),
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
		hints = [][2]string{{"↵", "send"}, {"↑↓", "choose"}, {"esc", "cancel"}}
	}
	return s.root.Paint(title, strings.Join(lines, "\n"), hints)
}

func (s *Surface) Footer() [][2]string {
	if len(s.prompts) == 0 {
		return [][2]string{{"esc", "cancel"}}
	}
	return [][2]string{{"↵", "send"}, {"↑↓", "choose"}, {"esc", "cancel"}}
}

func (s *Surface) Owner() surface.Owner { return surface.Manager }

func (s *Surface) Dismissible() bool { return true }

func (s *Surface) Leave(surface.Host) {}
