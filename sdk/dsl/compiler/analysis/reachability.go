package analysis

import (
	"fmt"

	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// Reachability reports the declarations no run of the mission can use:
// every action that no sequence of transitions from the Start action
// enters, and every event that no reachable action has a rule for. ast
// must already be linked, so every name its Mission stanza uses is
// declared.
func Reachability(ast *parser.Ast) []*buildtools.Warning {
	start := ast.Mission.Start
	if start == "" {
		return nil // no Mission, which the linker reports
	}
	reached := reachableActions(ast.Mission)

	var warnings []*buildtools.Warning
	for _, decl := range ast.Actions.Decls {
		if !reached[decl.Name] {
			msg := fmt.Sprintf("action %s is unreachable from the Start action %s", decl.Name, start)
			newWarning := &buildtools.Warning{
				Msg:    msg,
				File:   decl.Pos.Filename,
				Decl:   decl.Name,
				LineNo: uint32(decl.Pos.Line),
			}
			warnings = append(warnings, newWarning)
		}
	}
	monitored := monitoredEvents(ast.Mission, reached)
	for _, decl := range ast.Events.Decls {
		var msg string
		switch {
		case decl.Name == doneEvent:
			msg = fmt.Sprintf("event %s is never monitored: a %s rule always means its action finished", decl.Name, doneEvent)
		case !monitored[decl.Name]:
			msg = fmt.Sprintf("event %s is never monitored: no reachable action has a rule for it", decl.Name)
		default:
			continue // the event is monitored
		}
		newWarning := &buildtools.Warning{
			Msg:    msg,
			File:   decl.Pos.Filename,
			Decl:   decl.Name,
			LineNo: uint32(decl.Pos.Line),
		}
		warnings = append(warnings, newWarning)
	}
	return warnings
}

// reachableActions returns the set of actions reachable from mission's
// Start action by following any rule of any During block.
func reachableActions(mission *parser.MissionStanza) map[string]bool {
	// The mission as a graph: each action, mapped to the actions its rules
	// lead to
	next := map[string][]string{}
	for _, block := range mission.Blocks {
		for _, rule := range block.Rules {
			next[block.Action] = append(next[block.Action], rule.Next)
		}
	}

	// Search the graph from Start. work holds the actions reached but not
	// yet followed; each action enters it at most once, so cycles end
	reached := map[string]bool{mission.Start: true}
	work := []string{mission.Start}
	for len(work) > 0 {
		action := work[len(work)-1]
		work = work[:len(work)-1]
		for _, n := range next[action] {
			if !reached[n] {
				reached[n] = true
				work = append(work, n)
			}
		}
	}
	return reached
}

// monitoredEvents returns the set of events some run of mission monitors:
// those named by a rule in the During block of an action in reached.
func monitoredEvents(mission *parser.MissionStanza, reached map[string]bool) map[string]bool {
	monitored := map[string]bool{}
	for _, block := range mission.Blocks {
		if !reached[block.Action] {
			continue
		}
		for _, rule := range block.Rules {
			if rule.Event != doneEvent {
				monitored[rule.Event] = true
			}
		}
	}
	return monitored
}
