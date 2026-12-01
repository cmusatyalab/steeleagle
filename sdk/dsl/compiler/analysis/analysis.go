// Package analysis checks properties of a DSL mission that hold for every
// run of it, before the mission is compiled to Go.
package analysis

import (
	"fmt"

	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// doneEvent is the built-in event a rule names to transition when its
// action finishes. It must match the runtime's (see sdk/dsl/fsm).
const doneEvent = "done"

// Check runs every analysis on ast, which must already be linked, and
// returns what they find as warnings.
func Check(ast *parser.Ast) []*buildtools.Warning {
	return Reachability(ast)
}

// warning returns a warning attributed to decl.
func warning(decl *parser.Decl, format string, args ...any) *buildtools.Warning {
	return &buildtools.Warning{
		Msg:    fmt.Sprintf(format, args...),
		File:   decl.Pos.Filename,
		Decl:   decl.Name,
		LineNo: uint32(decl.Pos.Line),
	}
}
