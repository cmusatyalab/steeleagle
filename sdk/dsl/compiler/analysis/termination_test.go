package analysis

import (
	"slices"
	"strings"
	"testing"

	"github.com/cmusatyalab/steeleagle/sdk/buildtools"
	"github.com/cmusatyalab/steeleagle/sdk/dsl/compiler/parser"
)

// requireTermination fails the test unless Termination reports exactly one
// warning on each of lines, in order, for the mission src. It returns the
// warnings.
func requireTermination(t *testing.T, src string, lines ...uint32) []*buildtools.Warning {
	t.Helper()
	ast, err := parser.ParseFromSource([]byte(src))
	if err != nil {
		t.Fatalf("ParseFromSource() error = %v", err)
	}
	warnings := Termination(ast)
	var got []uint32
	for _, w := range warnings {
		got = append(got, w.LineNo)
	}
	if !slices.Equal(got, lines) {
		t.Fatalf("warnings on lines %v, want %v: %v", got, lines, warnings)
	}
	return warnings
}

// requireMsg fails the test unless w's message contains substr.
func requireMsg(t *testing.T, w *buildtools.Warning, substr string) {
	t.Helper()
	if !strings.Contains(w.Msg, substr) {
		t.Errorf("warning = %q, want it to contain %q", w.Msg, substr)
	}
}

// TestTerminationFinishes checks that a mission whose every path ends in an
// action without a done rule gets no warnings.
func TestTerminationFinishes(t *testing.T) {
	requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.GoToGlobalPosition fly()
    actions.Land land()
    actions.ReturnToHome rth()
Events:
    events.Battery lowbatt()
Mission:
Start takeoff
During takeoff:
    done -> fly
During fly:
    done    -> land
    lowbatt -> rth
`)
}

// TestTerminationLoopWithExit checks that a loop gets no warning when a rule
// leads out of it to an action that can end the mission, even though
// whether that rule is ever taken depends on an event.
func TestTerminationLoopWithExit(t *testing.T) {
	requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.Patrol patrol()
    actions.Wait scan()
    actions.Land land()
Events:
    events.Battery lowbatt()
Mission:
Start takeoff
During takeoff:
    done -> patrol
During patrol:
    done    -> scan
    lowbatt -> land
During scan:
    done -> patrol
`)
}

// TestTerminationNeverFinishes checks that when no run can finish, the loop
// runs end up in is reported at its first action's declaration, without the
// Start action that only leads into it, and that an action that could end
// the mission doesn't help when no run reaches it.
func TestTerminationNeverFinishes(t *testing.T) {
	warnings := requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.Patrol patrol()
    actions.Wait scan()
    actions.Land land()
Mission:
Start takeoff
During takeoff:
    done -> patrol
During patrol:
    done -> scan
During scan:
    done -> patrol
`, 3)
	requireMsg(t, warnings[0], "actions patrol, scan can never finish the mission: every action reachable from them has a done rule")
}

// TestTerminationLoopEntered checks that a loop that can't be left, entered
// from actions that can finish, is reported as a region of only its own
// actions, at the first one's declaration.
func TestTerminationLoopEntered(t *testing.T) {
	warnings := requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.GoToGlobalPosition fly()
    actions.Land land()
    actions.Patrol circle()
    actions.Wait pause()
Events:
    events.Satellites gpslost()
Mission:
Start takeoff
During takeoff:
    done -> fly
During fly:
    done    -> land
    gpslost -> circle
During circle:
    done -> pause
During pause:
    done -> circle
`, 5)
	requireMsg(t, warnings[0], "actions circle, pause can never finish the mission")
	if warnings[0].Decl != "circle" {
		t.Errorf("Decl = %q, want circle", warnings[0].Decl)
	}
}

// TestTerminationTwoLoops checks that two separate loops are reported
// separately, and that an action leading into both, but on neither, is in
// neither.
func TestTerminationTwoLoops(t *testing.T) {
	warnings := requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.GoToGlobalPosition fly()
    actions.Land land()
    actions.Hold split()
    actions.Patrol circle()
    actions.Wait pause()
    actions.Patrol spin()
    actions.Wait wobble()
Events:
    events.Satellites gpslost()
    events.Battery lowbatt()
Mission:
Start takeoff
During takeoff:
    done -> fly
During fly:
    done    -> land
    gpslost -> split
During split:
    done    -> circle
    lowbatt -> spin
During circle:
    done -> pause
During pause:
    done -> circle
During spin:
    done -> wobble
During wobble:
    done -> spin
`, 6, 8)
	requireMsg(t, warnings[0], "actions circle, pause can never finish the mission")
	requireMsg(t, warnings[1], "actions spin, wobble can never finish the mission")
	for _, w := range warnings {
		if strings.Contains(w.Msg, "split") {
			t.Errorf("warning = %q, want it not to name split, which is on no loop", w.Msg)
		}
	}
}

// TestTerminationRestartAction checks that an event rule from an action to
// itself, which restarts the action, gets no warning when the action can
// still end the mission.
func TestTerminationRestartAction(t *testing.T) {
	requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.Patrol patrol()
Events:
    events.Battery lowbatt()
Mission:
Start takeoff
During takeoff:
    done -> patrol
During patrol:
    lowbatt -> patrol
`)
}

// TestTerminationRepeatAction checks that a done rule from an action to
// itself, which repeats the action forever, puts the action in the region
// when nothing else leads out of it, and that a one-action region is named
// in the singular.
func TestTerminationRepeatAction(t *testing.T) {
	warnings := requireTermination(t, `Actions:
    actions.TakeOff takeoff()
    actions.Land land()
    actions.Patrol patrol()
Events:
    events.Satellites gpslost()
Mission:
Start takeoff
During takeoff:
    done    -> land
    gpslost -> patrol
During patrol:
    done -> patrol
`, 4)
	requireMsg(t, warnings[0], "action patrol can never finish the mission: every action reachable from it has a done rule")
}
