package label

import (
	"fmt"
	"math"
	"strings"
)

// States of a Check.
const (
	StateTodo    = "todo"
	StateWaiting = "waiting"
	StateDone    = "done"
	StateFailed  = "failed"
)

// Layout of the checklist template, in tenths of a millimetre.
const (
	checkLeft   = 20.0
	checkRight  = 600.0
	checkTop    = 275.0 // top of the first line
	checkPitch  = 52.0  // height of a line
	checkRows   = 13
	checkBox    = 34.0
	checkIndent = 36.0
	checkLevels = 4 // deeper lines keep this indentation
)

// checklist writes the product of an order, then one line with a state box for each of its options.
func checklist(b *strings.Builder, c Content) {
	code(b, c.Code, 255, 55, 345, 45, false)
	paragraph(b, c.Name, 255, 100, 345, 28, 3)
	paragraph(b, c.Category, 255, 222, 345, 26, 1)
	fmt.Fprintf(b, `<path data-part="rule" d="M20 258H600" stroke="#000" stroke-width="3"/>`)

	shown := c.Checklist
	if len(shown) > checkRows {
		shown = shown[:checkRows-1] // the last line tells how many are left out
	}
	y := checkTop
	for _, check := range shown {
		x := checkLeft + float64(min(max(check.Level, 0), checkLevels))*checkIndent
		stateBox(b, check.State, x, y+(checkPitch-checkBox)/2)
		x += checkBox + 14
		paragraph(b, check.Text, x, y+35, checkRight-x, 27, 1)
		y += checkPitch
	}
	if left := len(c.Checklist) - len(shown); left > 0 {
		paragraph(b, fmt.Sprintf("+ %d autres", left), checkLeft, y+35, checkRight-checkLeft, 27, 1)
	}
}

// stateBox draws the box of a check at x, y: empty, clock, tick or cross.
func stateBox(b *strings.Builder, state string, x, y float64) {
	mark := ""
	switch state {
	case StateWaiting:
		mark = `<circle cx="17" cy="17" r="10.5"/><path d="M17 10.5V17L21.5 20"/>`
	case StateDone:
		mark = `<path d="M7 18L14.5 25.5L27.5 8.5" stroke-width="5"/>`
	case StateFailed:
		mark = `<path d="M8 8L26 26M26 8L8 26" stroke-width="5"/>`
	default:
		state = StateTodo
	}
	fmt.Fprintf(b, `<g data-part="check" data-state="%s" transform="translate(%.2f %.2f)" fill="none" stroke="#000" stroke-width="3">`+
		`<rect x="1.5" y="1.5" width="%.0f" height="%.0f"/>%s</g>`, state, x, y, math.Floor(checkBox-3), math.Floor(checkBox-3), mark)
}
