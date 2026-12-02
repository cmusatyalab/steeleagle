// Package analysis checks properties of a DSL mission that hold for every
// run of it, before the mission is compiled to Go.
package analysis

import (
	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// doneEvent is the built-in event a rule names to transition when its
// action finishes. It must match the runtime's (see sdk/dsl/fsm).
const doneEvent = "done"

// Check runs every analysis on ast, which must already be linked, and
// returns what they find as warnings.
func Check(ast *parser.Ast) []*buildtools.Warning {
	return append(Reachability(ast), Termination(ast)...)
}
