package settings

import "slices"

// group is a heading the dialog's rows sit under; the heading folds.
type group struct {
	title  string
	fields []int
	// folded is whether the group starts folded: the ones used less.
	folded bool
}

// groups lists every dialog row exactly once, in the order the card paints.
var groups = []group{
	{title: "Appearance", fields: []int{FieldTheme, FieldThemeAuto, FieldBackground, FieldGlyphs, FieldMotion, FieldDensity, FieldSessionLayout, FieldHeader, FieldStats, FieldUsage}},
	{title: "Sessions", fields: []int{FieldTool, FieldFocusKey, FieldArrowStep, FieldMouse, FieldWorktree, FieldBaseFetch, FieldCoordination, FieldEditor, FieldCLIs}},
	{title: "Review", fields: []int{FieldLayout, FieldReviewScope}, folded: true},
	{title: "Notifications", fields: []int{FieldNotify, FieldNotifyFinish}, folded: true},
	{title: "Workspace", fields: []int{FieldKeybindings, FieldPrompts, FieldEnvs}},
	{title: "Help", fields: []int{FieldSetup, FieldDocs, FieldBugReport, FieldFeatureRequest, FieldUpdate}, folded: true},
}

// headingField is the cursor value that rests on group g's heading.
func headingField(g int) int { return FieldCount + g }

// groupOf is the group a cursor value belongs to: a heading's own, or the
// one holding the row.
func groupOf(field int) int {
	if field >= FieldCount {
		return field - FieldCount
	}
	for i, g := range groups {
		if slices.Contains(g.fields, field) {
			return i
		}
	}
	return 0
}

func foldedGroups() []bool {
	folded := make([]bool, len(groups))
	for i, g := range groups {
		folded[i] = g.folded
	}
	return folded
}

func (s *State) isFolded(g int) bool { return g < len(s.Folded) && s.Folded[g] }

func (s *State) setFolded(g int, folded bool) {
	if len(s.Folded) < len(groups) {
		s.Folded = append(s.Folded, make([]bool, len(groups)-len(s.Folded))...)
	}
	s.Folded[g] = folded
}

// toggleGroup folds or unfolds a group. A fold takes the cursor to the
// heading, so it never rests on a row that is gone.
func (s *State) toggleGroup(g int) {
	folded := !s.isFolded(g)
	s.setFolded(g, folded)
	if folded && groupOf(s.Field) == g {
		s.Field = headingField(g)
	}
}

// order is the cursor values the card paints, top to bottom: each heading,
// then its rows unless it is folded.
func (s *State) order() []int {
	out := make([]int, 0, FieldCount+len(groups))
	for i, g := range groups {
		out = append(out, headingField(i))
		if s.isFolded(i) {
			continue
		}
		for _, field := range g.fields {
			if field != FieldEnvs || !s.envsHidden {
				out = append(out, field)
			}
		}
	}
	return out
}

// stepGroup moves the cursor to the next group's heading, or the previous
// one's, wrapping.
func (s *State) stepGroup(delta int) {
	g := groupOf(s.Field)
	if delta < 0 && s.Field != headingField(g) {
		delta = 0
	}
	s.Field = headingField((g + delta + len(groups)) % len(groups))
}
