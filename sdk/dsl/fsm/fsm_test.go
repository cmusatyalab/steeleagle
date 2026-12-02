package fsm

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cmusatyalab/steeleagle/sdk"
	"github.com/cmusatyalab/steeleagle/sdk/dsl"
)

// TestStartRunsActionsThroughDoneToTerminalAction checks that Start drives
// the mission from its start action through a "done" transition into a
// terminal action (one with no declared transitions), returning nil once
// that terminal action's Execute call finishes without error.
func TestStartRunsActionsThroughDoneToTerminalAction(t *testing.T) {
	var aRan, bRan bool
	actions := map[string]dsl.Action{
		"a": &fakeAction{execute: func(v sdk.Vehicle) error { aRan = true; return nil }},
		"b": &fakeAction{execute: func(v sdk.Vehicle) error { bRan = true; return nil }},
	}
	transitions := map[string]map[string]string{"a": {"done": "b"}}
	d := NewDslFsm("a", transitions, actions, nil, dsl.MissionData{}, nil)

	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start() = %v, want nil", err)
	}
	if !aRan || !bRan {
		t.Fatalf("aRan=%v bRan=%v, want both true", aRan, bRan)
	}
}

// TestStartFiresTransitionOnEventMonitor checks that when an event's
// Monitor call returns true, the FSM fires that event's transition and
// cancels the context of the action still racing against it.
func TestStartFiresTransitionOnEventMonitor(t *testing.T) {
	aCancelled := make(chan struct{})
	actions := map[string]dsl.Action{
		"a": &fakeAction{execute: func(v sdk.Vehicle) error {
			<-v.Ctx().Done()
			close(aCancelled)
			return v.Ctx().Err()
		}},
		"b": &fakeAction{execute: func(v sdk.Vehicle) error { return nil }},
	}
	events := map[string]dsl.Event{
		"seen": &fakeEvent{monitor: func(v sdk.Vehicle) (bool, error) { return true, nil }},
	}
	transitions := map[string]map[string]string{"a": {"seen": "b"}}
	d := NewDslFsm("a", transitions, actions, events, dsl.MissionData{}, nil)

	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start() = %v, want nil", err)
	}
	select {
	case <-aCancelled:
	case <-time.After(time.Second):
		t.Fatal("action a's context was never cancelled after event \"seen\" won the race")
	}
}

// TestStartReturnsActionExecuteError checks that an error from an action's
// Execute call aborts the mission and is returned from Start.
func TestStartReturnsActionExecuteError(t *testing.T) {
	wantErr := errors.New("boom")
	actions := map[string]dsl.Action{
		"a": &fakeAction{execute: func(v sdk.Vehicle) error { return wantErr }},
	}
	d := NewDslFsm("a", nil, actions, nil, dsl.MissionData{}, nil)

	err := d.Start(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Start() = %v, want error wrapping %v", err, wantErr)
	}
}

// TestStartReturnsEventMonitorError checks that an error from an event's
// Monitor call aborts the mission and is returned from Start.
func TestStartReturnsEventMonitorError(t *testing.T) {
	wantErr := errors.New("boom")
	actions := map[string]dsl.Action{
		"a": &fakeAction{execute: func(v sdk.Vehicle) error {
			<-v.Ctx().Done()
			return v.Ctx().Err()
		}},
	}
	events := map[string]dsl.Event{
		"seen": &fakeEvent{monitor: func(v sdk.Vehicle) (bool, error) { return false, wantErr }},
	}
	transitions := map[string]map[string]string{"a": {"seen": "b"}}
	d := NewDslFsm("a", transitions, actions, events, dsl.MissionData{}, nil)

	err := d.Start(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Start() = %v, want error wrapping %v", err, wantErr)
	}
}

// TestStartRepeatsActionOnDoneRuleToItself checks that a "done" rule from
// an action to itself runs the action again each time it finishes, instead
// of aborting the mission.
func TestStartRepeatsActionOnDoneRuleToItself(t *testing.T) {
	stop := errors.New("stop")
	var runs atomic.Int32
	actions := map[string]dsl.Action{
		"patrol": &fakeAction{execute: func(v sdk.Vehicle) error {
			if runs.Add(1) == 3 {
				return stop // end the mission on the third run
			}
			return nil
		}},
	}
	transitions := map[string]map[string]string{"patrol": {"done": "patrol"}}
	d := NewDslFsm("patrol", transitions, actions, nil, dsl.MissionData{}, nil)

	if err := d.Start(context.Background()); !errors.Is(err, stop) {
		t.Fatalf("Start() = %v, want error wrapping %v", err, stop)
	}
	if got := runs.Load(); got != 3 {
		t.Errorf("patrol ran %d times, want 3", got)
	}
}

// TestStartRestartsActionOnEventRuleToItself checks that an event rule from
// an action to itself cancels the running action and starts it again.
func TestStartRestartsActionOnEventRuleToItself(t *testing.T) {
	var entries, fired atomic.Int32
	firstStarted := make(chan struct{})
	actions := map[string]dsl.Action{
		"patrol": &fakeAction{execute: func(v sdk.Vehicle) error {
			if entries.Add(1) == 1 {
				// The first entry runs until the event cancels it
				close(firstStarted)
				<-v.Ctx().Done()
				return v.Ctx().Err()
			}
			return nil // any later entry finishes, ending the mission
		}},
	}
	events := map[string]dsl.Event{
		"lowbatt": &fakeEvent{monitor: func(v sdk.Vehicle) (bool, error) {
			if fired.Add(1) == 1 {
				// Fire once, but only after the first entry's action has
				// started, since goroutines can start in any order
				<-firstStarted
				return true, nil
			}
			<-v.Ctx().Done()
			return false, nil
		}},
	}
	transitions := map[string]map[string]string{"patrol": {"lowbatt": "patrol"}}
	d := NewDslFsm("patrol", transitions, actions, events, dsl.MissionData{}, nil)

	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start() = %v, want nil", err)
	}
	if got := entries.Load(); got != 2 {
		t.Errorf("patrol was entered %d times, want 2", got)
	}
}

// TestStartEndsMissionWhenDoneHasNoMatchingRule checks that when an
// action's Execute call finishes but the current state has no "done" rule
// (only an event rule that never fires), the mission ends normally instead
// of hanging forever waiting on the event.
func TestStartEndsMissionWhenDoneHasNoMatchingRule(t *testing.T) {
	actions := map[string]dsl.Action{
		"a": &fakeAction{execute: func(v sdk.Vehicle) error { return nil }},
	}
	events := map[string]dsl.Event{
		"seen": &fakeEvent{monitor: func(v sdk.Vehicle) (bool, error) {
			<-v.Ctx().Done()
			return false, nil
		}},
	}
	transitions := map[string]map[string]string{"a": {"seen": "b"}}
	d := NewDslFsm("a", transitions, actions, events, dsl.MissionData{}, nil)

	done := make(chan error, 1)
	go func() { done <- d.Start(context.Background()) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Start() = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal(`Start did not return promptly when the action finished with no matching "done" rule`)
	}
}
