package presentation

import "slices"

// Motion is how much the Runs Overview moves: every case, the state-change
// sweep alone, or nothing.
type Motion string

const (
	MotionFull   Motion = "full"
	MotionSubtle Motion = "subtle"
	MotionOff    Motion = "off"

	MotionSetting = "motion"
)

// Motions are the stored values in the order the Settings row steps them.
var Motions = []string{string(MotionFull), string(MotionSubtle), string(MotionOff)}

// ParseMotion reads a stored value, falling back to full.
func ParseMotion(stored string) Motion {
	if slices.Contains(Motions, stored) {
		return Motion(stored)
	}
	return MotionFull
}

// Turns reports whether a running row's glyph turns and a fold takes two
// frames. The zero value is full, the default.
func (m Motion) Turns() bool { return m != MotionSubtle && m != MotionOff }

// Sweeps reports whether a row that changed state sweeps.
func (m Motion) Sweeps() bool { return m != MotionOff }
