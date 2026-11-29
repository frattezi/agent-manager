package rebuild

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
)

func phases(events []Event, state State) []Phase {
	var got []Phase
	for _, e := range events {
		if e.State == state {
			got = append(got, e.Phase)
		}
	}
	return got
}

func TestMainReportsEveryPhaseInOrderWithItsFact(t *testing.T) {
	var out bytes.Buffer
	steps, _, _ := mainSteps(nil)
	req := request(t, &out)
	req.Main = true
	var events []Event
	req.Progress = func(e Event) { events = append(events, e) }
	if _, err := Run(steps, req); err != nil {
		t.Fatal(err)
	}
	want := []Phase{PhaseFetch, PhaseExport, PhaseBuild, PhaseCheck, PhaseArchive, PhaseInstall}
	if got := phases(events, Running); !slices.Equal(got, want) {
		t.Fatalf("started %v, want %v", got, want)
	}
	if got := phases(events, Done); !slices.Equal(got, want) {
		t.Fatalf("finished %v, want %v", got, want)
	}
	for _, e := range events {
		if e.State == Done && e.Phase == PhaseFetch && e.Fact != "def5678" {
			t.Fatalf("fetch produced %q", e.Fact)
		}
		if e.State == Done && e.Phase == PhaseBuild && e.Fact != "0.40.0-3-gdef5678" {
			t.Fatalf("build produced %q", e.Fact)
		}
	}
}

func TestAFailedPhaseIsReportedAndNothingAfterItRuns(t *testing.T) {
	var out bytes.Buffer
	steps, _, _ := mainSteps(errors.New("exit status 1"))
	req := request(t, &out)
	req.Main = true
	var events []Event
	req.Progress = func(e Event) { events = append(events, e) }
	if _, err := Run(steps, req); err == nil {
		t.Fatal("a failed build succeeded")
	}
	last := events[len(events)-1]
	if last.Phase != PhaseBuild || last.State != Failed || last.Err == nil {
		t.Fatalf("the last event is %+v", last)
	}
	if got := phases(events, Running); slices.Contains(got, PhaseArchive) || slices.Contains(got, PhaseInstall) {
		t.Fatalf("started %v after the failure", got)
	}
}

func TestACheckoutRunReportsNoFetchOrExport(t *testing.T) {
	var out bytes.Buffer
	steps, _ := stubSteps(nil)
	req := request(t, &out)
	var events []Event
	req.Progress = func(e Event) { events = append(events, e) }
	if _, err := Run(steps, req); err != nil {
		t.Fatal(err)
	}
	if got := phases(events, Running); slices.Contains(got, PhaseFetch) || slices.Contains(got, PhaseExport) {
		t.Fatalf("started %v", got)
	}
}

func TestACancelBeforeTheInstallStopsItAfterTheArchive(t *testing.T) {
	var out bytes.Buffer
	steps, calls, _ := mainSteps(nil)
	req := request(t, &out)
	req.Main = true
	ctx, cancel := context.WithCancel(context.Background())
	req.Context = ctx
	req.Progress = func(e Event) {
		if e.Phase == PhaseArchive && e.State == Done {
			cancel()
		}
	}
	if _, err := Run(steps, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	for _, call := range *calls {
		if call == "install" {
			t.Fatal("installed after a cancel")
		}
	}
}
