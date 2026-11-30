package workq

import (
	"reflect"
	"testing"
)

func tk(seq int, prio int, class string, cores, mem int, whole bool, state string) Ticket {
	return Ticket{Seq: seq, Priority: prio, Class: class, Cores: cores, MemMB: mem, Whole: whole, State: state}
}

func seqs(ts []Ticket) []int {
	out := []int{}
	for _, t := range ts {
		out = append(out, t.Seq)
	}
	return out
}

var budget8 = Budget{Cores: 8, MemMB: 8192}

func TestOrderWaitingInteractiveJumpsAhead(t *testing.T) {
	in := []Ticket{
		tk(1, PriorityLane, "suite", 8, 3000, true, StateWaiting),
		tk(2, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
		tk(3, PriorityInteractive, "typecheck", 1, 1000, false, StateWaiting),
		tk(4, PriorityInteractive, "files", 2, 1000, false, StateWaiting),
	}
	got := seqs(OrderWaiting(in))
	want := []int{3, 4, 1, 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestOrderWaitingDropsRunning(t *testing.T) {
	in := []Ticket{
		tk(1, PriorityLane, "suite", 8, 3000, true, StateRunning),
		tk(2, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
	}
	got := seqs(OrderWaiting(in))
	if !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("order = %v, want [2]", got)
	}
}

func TestAdmitFirstComeFirstServedWithinPriority(t *testing.T) {
	waiting := []Ticket{
		tk(5, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
		tk(6, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
	}
	got := seqs(Admit(nil, waiting, budget8))
	if !reflect.DeepEqual(got, []int{5, 6}) {
		t.Fatalf("admitted = %v, want [5 6]", got)
	}
}

func TestAdmitHoldsWhenBudgetFull(t *testing.T) {
	running := []Ticket{tk(1, PriorityLane, "files", 7, 1000, false, StateRunning)}
	waiting := []Ticket{tk(2, PriorityLane, "files", 2, 1000, false, StateWaiting)}
	if got := Admit(running, waiting, budget8); len(got) != 0 {
		t.Fatalf("admitted %v, want none (7+2 > 8 cores)", seqs(got))
	}
}

func TestAdmitAdmitsWhileFits(t *testing.T) {
	running := []Ticket{tk(1, PriorityLane, "files", 6, 1000, false, StateRunning)}
	waiting := []Ticket{tk(2, PriorityLane, "files", 2, 1000, false, StateWaiting)}
	got := seqs(Admit(running, waiting, budget8))
	if !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("admitted = %v, want [2]", got)
	}
}

func TestAdmitHoldsOnMemoryCeiling(t *testing.T) {
	running := []Ticket{tk(1, PriorityLane, "lint", 1, 7000, false, StateRunning)}
	waiting := []Ticket{tk(2, PriorityLane, "typecheck", 1, 1500, false, StateWaiting)}
	if got := Admit(running, waiting, budget8); len(got) != 0 {
		t.Fatalf("admitted %v, want none (7000+1500 > 8192 MB)", seqs(got))
	}
}

func TestAdmitWholeClassWaitsForEmptyMachine(t *testing.T) {
	running := []Ticket{tk(1, PriorityLane, "build", 1, 500, false, StateRunning)}
	waiting := []Ticket{tk(2, PriorityLane, "suite", 2, 3000, true, StateWaiting)}
	if got := Admit(running, waiting, budget8); len(got) != 0 {
		t.Fatalf("admitted %v, want none (whole class needs the whole budget)", seqs(got))
	}
	if got := seqs(Admit(nil, waiting, budget8)); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("admitted = %v on empty machine, want [2]", got)
	}
}

func TestAdmitWholeClassBlocksEverythingBehindIt(t *testing.T) {
	waiting := []Ticket{
		tk(2, PriorityLane, "suite", 8, 3000, true, StateWaiting),
		tk(3, PriorityLane, "build", 1, 500, false, StateWaiting),
	}
	got := seqs(Admit(nil, waiting, budget8))
	if !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("admitted = %v, want [2] only", got)
	}
}

func TestAdmitStrictHeadOfLine(t *testing.T) {
	// A small job behind a head that does not fit waits too, so the head
	// (often a whole suite) is never starved by a stream of small jobs.
	running := []Ticket{tk(1, PriorityLane, "files", 4, 1000, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "suite", 8, 3000, true, StateWaiting),
		tk(3, PriorityLane, "build", 1, 500, false, StateWaiting),
	}
	if got := Admit(running, waiting, budget8); len(got) != 0 {
		t.Fatalf("admitted %v, want none (head-of-line)", seqs(got))
	}
}

func TestAdmitOversizedJobRunsAloneOnEmptyMachine(t *testing.T) {
	waiting := []Ticket{tk(2, PriorityLane, "custom", 12, 20000, false, StateWaiting)}
	got := seqs(Admit(nil, waiting, budget8))
	if !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("admitted = %v, want [2]", got)
	}
}

func TestAdmitInteractiveGoesFirstButNeverPreempts(t *testing.T) {
	running := []Ticket{tk(1, PriorityLane, "suite", 8, 3000, true, StateRunning)}
	waiting := OrderWaiting([]Ticket{
		tk(2, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
		tk(3, PriorityInteractive, "typecheck", 1, 1000, false, StateWaiting),
	})
	if got := Admit(running, waiting, budget8); len(got) != 0 {
		t.Fatalf("admitted %v while a whole suite runs, want none", seqs(got))
	}
	got := seqs(Admit(nil, waiting, budget8))
	if !reflect.DeepEqual(got, []int{3, 2}) {
		t.Fatalf("admitted = %v, want [3 2]", got)
	}
}

func TestGrantCores(t *testing.T) {
	cases := []struct {
		t    Ticket
		want int
	}{
		{tk(1, 0, "suite", 2, 0, true, ""), 8},
		{tk(1, 0, "files", 2, 0, false, ""), 2},
		{tk(1, 0, "custom", 20, 0, false, ""), 8},
		{tk(1, 0, "custom", 0, 0, false, ""), 1},
	}
	for _, c := range cases {
		if got := c.t.Need(budget8).Cores; got != c.want {
			t.Errorf("%s cores=%d whole=%v: need %d, want %d", c.t.Class, c.t.Cores, c.t.Whole, got, c.want)
		}
	}
}

var budget12 = Budget{Cores: 12, MemMB: 16384}

// lengths answers fixed remaining or estimated seconds by seq; a seq it
// does not name has no estimate.
func lengths(m map[int]float64) func(Ticket) (float64, bool) {
	return func(t Ticket) (float64, bool) {
		v, ok := m[t.Seq]
		return v, ok
	}
}

func TestBackfillAdmitsAShortJobThatEndsBeforeTheHeadCanStart(t *testing.T) {
	running := []Ticket{tk(1, PriorityInteractive, "check", 7, 4096, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 4096, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 2816, false, StateWaiting),
		tk(4, PriorityLane, "files", 2, 2816, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget12, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600, 3: 120, 4: 300})))
	if !reflect.DeepEqual(got, []int{3, 4}) {
		t.Fatalf("admitted = %v, want [3 4]", got)
	}
}

func TestBackfillHoldsAJobThatWouldOutlastTheHeadsWaitAndCrowdIt(t *testing.T) {
	// At the shadow the head takes 7 of 8 cores, so a 2-core job still
	// running then would hold the head back.
	running := []Ticket{tk(1, PriorityInteractive, "check", 6, 2048, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 2048, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 1024, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget8, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600, 3: 900})))
	if len(got) != 0 {
		t.Fatalf("admitted = %v, want none", got)
	}
}

func TestBackfillHoldsAJobWithNoEstimateThatWouldCrowdTheHead(t *testing.T) {
	running := []Ticket{tk(1, PriorityInteractive, "check", 6, 2048, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 2048, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 1024, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget8, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600})))
	if len(got) != 0 {
		t.Fatalf("admitted = %v, want none", got)
	}
}

func TestBackfillAdmitsAnyJobThatFitsBesideTheHeadOnceItStarts(t *testing.T) {
	// At the shadow the head takes 7 of 12 cores and leaves 5, so a
	// 2-core job delays it however long it runs, estimate or none, and a
	// third 2-core job does not fit what the second leaves.
	running := []Ticket{tk(1, PriorityInteractive, "check", 7, 4096, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 4096, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 2816, false, StateWaiting),
		tk(4, PriorityLane, "files", 2, 2816, false, StateWaiting),
		tk(5, PriorityLane, "files", 2, 2816, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget12, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600, 3: 900})))
	if !reflect.DeepEqual(got, []int{3, 4}) {
		t.Fatalf("admitted = %v, want [3 4]", got)
	}
}

func TestBackfillHoldsEverythingWhenARunningJobHasNoEstimate(t *testing.T) {
	running := []Ticket{tk(1, PriorityInteractive, "check", 7, 4096, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 4096, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 2816, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget12, lengths(nil), lengths(map[int]float64{2: 600, 3: 60})))
	if len(got) != 0 {
		t.Fatalf("admitted = %v, want none", got)
	}
}

func TestBackfillHoldsAJobThatDoesNotFitTheFreeBudget(t *testing.T) {
	running := []Ticket{tk(1, PriorityInteractive, "check", 7, 4096, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 4096, false, StateWaiting),
		tk(3, PriorityLane, "files", 6, 2816, false, StateWaiting),
		tk(4, PriorityLane, "files", 2, 13000, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget12, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600, 3: 60, 4: 60})))
	if len(got) != 0 {
		t.Fatalf("admitted = %v, want none", got)
	}
}

func TestBackfillAdmitsWhatStrictAdmitDoesFirst(t *testing.T) {
	waiting := []Ticket{
		tk(5, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
		tk(6, PriorityLane, "typecheck", 1, 1000, false, StateWaiting),
	}
	got := seqs(Backfill(nil, waiting, budget8, lengths(nil), lengths(nil)))
	if !reflect.DeepEqual(got, []int{5, 6}) {
		t.Fatalf("admitted = %v, want [5 6]", got)
	}
}

func TestBackfillAdmitsAShortJobThatWouldCrowdTheHeadButEndsFirst(t *testing.T) {
	running := []Ticket{tk(1, PriorityInteractive, "check", 6, 2048, false, StateRunning)}
	waiting := []Ticket{
		tk(2, PriorityLane, "check", 7, 2048, false, StateWaiting),
		tk(3, PriorityLane, "files", 2, 1024, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget8, lengths(map[int]float64{1: 600}), lengths(map[int]float64{2: 600, 3: 120})))
	if !reflect.DeepEqual(got, []int{3}) {
		t.Fatalf("admitted = %v, want [3]", got)
	}
}

func TestBackfillStopsAtTheSpareThatEarlierBackfillsTook(t *testing.T) {
	// 6 cores are free now, but at the shadow the head leaves 3: one
	// 2-core job with no estimate takes the spare, and the next waits.
	running := []Ticket{
		tk(1, PriorityInteractive, "check", 4, 2048, false, StateRunning),
		tk(2, PriorityInteractive, "lint", 2, 1024, false, StateRunning),
	}
	waiting := []Ticket{
		tk(3, PriorityLane, "check", 7, 2048, false, StateWaiting),
		tk(4, PriorityLane, "files", 2, 1024, false, StateWaiting),
		tk(5, PriorityLane, "files", 2, 1024, false, StateWaiting),
		tk(6, PriorityLane, "files", 2, 1024, false, StateWaiting),
	}
	got := seqs(Backfill(running, waiting, budget12, lengths(map[int]float64{1: 600, 2: 1200}), lengths(map[int]float64{3: 600})))
	if !reflect.DeepEqual(got, []int{4}) {
		t.Fatalf("admitted = %v, want [4]", got)
	}
}
