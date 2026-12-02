package analysis

import (
	"fmt"
	"strings"

	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// Termination reports the loops no run can leave and finish: loops of
// reachable actions from which no chain of rules reaches an action with no
// done rule, which is how a mission ends normally. A run that enters one can
// only loop forever, get stuck in an action, or abort. ast must already be
// linked.
func Termination(ast *parser.Ast) []*buildtools.Warning {
	mission := ast.Mission
	if mission.Start == "" {
		return nil // no Mission, which the linker reports
	}
	finishing := finishingActions(ast)
	reached := reachableActions(mission)

	// The mission as a graph: each action, mapped to the actions its rules
	// lead to
	next := map[string][]string{}
	for _, block := range mission.Blocks {
		for _, rule := range block.Rules {
			next[block.Action] = append(next[block.Action], rule.Next)
		}
	}

	// The stuck actions, in the order they're declared, each mapped to the
	// actions it reaches by following one or more rules
	var stuck []*parser.Decl
	reaches := map[string]map[string]bool{}
	for _, decl := range ast.Actions.Decls {
		if reached[decl.Name] && !finishing[decl.Name] {
			stuck = append(stuck, decl)
			reaches[decl.Name] = successors(decl.Name, next)
		}
	}

	// Group the stuck actions on a loop, i.e. that reach themselves, into
	// loops: two are in the same loop when each reaches the other
	var warnings []*buildtools.Warning
	grouped := map[string]bool{}
	for _, decl := range stuck {
		a := decl.Name
		if grouped[a] || !reaches[a][a] {
			continue // already in a loop, or on none
		}
		var loop []string
		for _, other := range stuck {
			b := other.Name
			if reaches[a][b] && reaches[b][a] {
				loop = append(loop, b)
				grouped[b] = true
			}
		}

		msg := fmt.Sprintf("actions %s can never finish the mission: every action reachable from them has a done rule", strings.Join(loop, ", "))
		if len(loop) == 1 {
			msg = fmt.Sprintf("action %s can never finish the mission: every action reachable from it has a done rule", loop[0])
		}
		warnings = append(warnings, &buildtools.Warning{
			Msg:    msg,
			File:   decl.Pos.Filename,
			Decl:   a,
			LineNo: uint32(decl.Pos.Line),
		})
	}
	return warnings
}

// successors returns the set of actions reachable from action by following
// one or more rules along next. action itself is in the set only if a chain
// of rules leads back to it.
func successors(action string, next map[string][]string) map[string]bool {
	reached := map[string]bool{}
	work := []string{action} // actions reached but not yet followed
	for len(work) > 0 {
		a := work[len(work)-1]
		work = work[:len(work)-1]
		for _, n := range next[a] {
			if !reached[n] {
				reached[n] = true
				work = append(work, n)
			}
		}
	}
	return reached
}

// finishingActions returns the set of actions from which a run can finish
// the mission: those with a path of rules to an action that has no done
// rule, which ends the mission when it finishes.
func finishingActions(ast *parser.Ast) map[string]bool {
	// The mission as a graph, backwards: each action, mapped to the actions
	// with a rule leading to it. Also note which actions have a done rule
	prev := map[string][]string{}
	hasDone := map[string]bool{}
	for _, block := range ast.Mission.Blocks {
		for _, rule := range block.Rules {
			prev[rule.Next] = append(prev[rule.Next], block.Action)
			if rule.Event == doneEvent {
				hasDone[block.Action] = true
			}
		}
	}

	// Search the graph backwards from the actions without a done rule. work
	// holds the actions reached but not yet followed; each action enters it
	// at most once, so cycles end
	finishing := map[string]bool{}
	var work []string
	for _, decl := range ast.Actions.Decls {
		if !hasDone[decl.Name] {
			finishing[decl.Name] = true
			work = append(work, decl.Name)
		}
	}
	for len(work) > 0 {
		action := work[len(work)-1]
		work = work[:len(work)-1]
		for _, p := range prev[action] {
			if !finishing[p] {
				finishing[p] = true
				work = append(work, p)
			}
		}
	}
	return finishing
}
