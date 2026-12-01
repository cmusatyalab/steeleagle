package buildtools

import "fmt"

// Warning is a problem a dsl analyzer finds in the mission semantics
type Warning struct {
	Msg    string // what the problem is
	File   string // the file the warning is about
	Decl   string // the declaration the warning is about
	LineNo uint32 // the line the warning is about (optional)
}

// String formats w as "file:line: message"
func (w *Warning) Format() string {
	switch {
	case w.File != "" && w.LineNo > 0:
		return fmt.Sprintf("%s:%d: %s", w.File, w.LineNo, w.Msg)
	case w.File != "":
		return fmt.Sprintf("%s: %s", w.File, w.Msg)
	default:
		return w.Msg
	}
}
