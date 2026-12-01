package analysis

import (
	"strings"
	"testing"

	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// requireWarnings fails the test unless Reachability reports exactly one
// warning for each of decls, in order, for the mission src. It returns the
// warnings.
func requireWarnings(t *testing.T, src string, decls ...string) []*buildtools.Warning {
	t.Helper()
	ast, err := parser.ParseFromSource([]byte(src))
	if err != nil {
		t.Fatalf("ParseFromSource() error = %v", err)
	}
	warnings := Reachability(ast)
	var got []string
	for _, w := range warnings {
		got = append(got, w.Decl)
	}
	if strings.Join(got, ",") != strings.Join(decls, ",") {
		t.Fatalf("warnings for %v, want %v: %v", got, decls, warnings)
	}
	return warnings
}

// TestReachabilityAllReachable checks that a mission whose every action and
// event can be used gets no warnings, including when a rule loops back to
// the Start action.
func TestReachabilityAllReachable(t *testing.T) {
	requireWarnings(t, `Actions:
    actions.TakeOff takeoff()
    actions.Patrol patrol()
    actions.ReturnToHome rth()
Events:
    events.Battery lowbatt()
Mission:
Start takeoff
During takeoff:
    done -> patrol
During patrol:
    done    -> takeoff
    lowbatt -> rth
`)
}

// TestReachabilityUnreachableAction checks that an action no rule leads to
// is reported against its declaration.
func TestReachabilityUnreachableAction(t *testing.T) {
	warnings := requireWarnings(t, `Actions:
    actions.TakeOff takeoff()
    actions.Land land()
    actions.Patrol patrol()
Mission:
Start takeoff
During takeoff:
    done -> land
`, "patrol")
	w := warnings[0]
	if w.LineNo != 4 {
		t.Errorf("LineNo = %d, want 4, the line patrol is declared on", w.LineNo)
	}
	if want := "action patrol is unreachable from the Start action takeoff"; w.Msg != want {
		t.Errorf("warning = %q, want %q", w.Msg, want)
	}
}

// TestReachabilityOnlyFromStart checks that an action whose only incoming
// rules come from unreachable actions is itself unreachable: a rule leading
// to it isn't enough.
func TestReachabilityOnlyFromStart(t *testing.T) {
	requireWarnings(t, `Actions:
    actions.TakeOff takeoff()
    actions.Patrol patrol()
    actions.Land land()
Mission:
Start takeoff
During patrol:
    done -> land
`, "patrol", "land")
}

// TestReachabilityUnmonitoredEvents checks that an event is reported both
// when no rule names it and when only unreachable actions have rules for
// it, and that an action reached only through an event rule is reachable.
func TestReachabilityUnmonitoredEvents(t *testing.T) {
	requireWarnings(t, `Actions:
    actions.TakeOff takeoff()
    actions.Land land()
    actions.Patrol patrol()
Events:
    events.Battery lowbatt()
    events.TimeElapsed timeout()
    events.Satellites gps()
Mission:
Start takeoff
During takeoff:
    lowbatt -> land
During patrol:
    timeout -> land
`, "patrol", "timeout", "gps")
}

// TestReachabilityEventNamedDone checks that an event declared as done is
// reported even when a reachable action has a done rule, since that rule
// means the action finished and the runtime never monitors the event.
func TestReachabilityEventNamedDone(t *testing.T) {
	warnings := requireWarnings(t, `Actions:
    actions.TakeOff takeoff()
    actions.Land land()
Events:
    events.TimeElapsed done()
Mission:
Start takeoff
During takeoff:
    done -> land
`, "done")
	if !strings.Contains(warnings[0].Msg, "always means its action finished") {
		t.Errorf("warning = %q, want it to explain that done rules mean the action finished", warnings[0].Msg)
	}
}
