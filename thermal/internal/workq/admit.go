// Package workq is coolant's machine-wide work queue: the door every
// CPU- or memory-heavy job on the machine goes through (`thermo run`),
// and the horizon view of it (`thermo queue`).
//
// The queue is a directory of ticket files under ~/.coolant/queue/.
// Every read-modify-write happens under flock on queue.lock; each holder
// keeps flock on its own ticket for its whole life, so a ticket whose
// lock is free belongs to a dead holder and is removed by whoever sees
// it next. No wait has a clock: a wait ends when the work ahead ends.
package workq

import "sort"

// Priorities: lower is served first. An unmarked caller is interactive;
// a launcher marks its sessions with COOLANT_LANE.
const (
	PriorityInteractive = 0
	PriorityLane        = 1
)

// Ticket states.
const (
	StateWaiting = "waiting"
	StateRunning = "running"
)

// Budget is cores and memory: the enforce-mode admission limit for the
// sum of running jobs, and what one admitted job draws from it.
type Budget struct {
	Cores int `json:"cores"`
	MemMB int `json:"memory_mb"`
}

// Need answers the cores and memory this ticket takes from budget b.
// A whole class takes the whole core budget; any other class takes its
// declared cores, at least 1 and at most the budget.
func (t Ticket) Need(b Budget) Budget {
	c := t.Cores
	if t.Whole || c > b.Cores {
		c = b.Cores
	}
	if c < 1 {
		c = 1
	}
	return Budget{Cores: c, MemMB: t.MemMB}
}

// OrderWaiting answers the waiting tickets in service order: by
// priority (interactive first), then first come, first served.
func OrderWaiting(ts []Ticket) []Ticket {
	out := make([]Ticket, 0, len(ts))
	for _, t := range ts {
		if t.State == StateWaiting {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		return out[i].Seq < out[j].Seq
	})
	return out
}

// Admit answers the prefix of waiting (already in service order) that
// may start now alongside running. It admits the head while the running
// total plus the head's need fits the budget, or when nothing is running
// at all — so a job bigger than the budget runs alone rather than never.
// It stops at the first job that does not fit: strict head-of-line, so a
// whole-suite job is not starved by a stream of small ones.
func Admit(running, waiting []Ticket, b Budget) []Ticket {
	var usedC, usedM int
	for _, r := range running {
		need := r.Need(b)
		usedC += need.Cores
		usedM += need.MemMB
	}
	var out []Ticket
	for _, w := range waiting {
		need := w.Need(b)
		busy := len(running)+len(out) > 0
		if busy && (usedC+need.Cores > b.Cores || usedM+need.MemMB > b.MemMB) {
			break
		}
		out = append(out, w)
		usedC += need.Cores
		usedM += need.MemMB
	}
	return out
}

// Backfill answers what Admit admits, then each later waiter that may
// start ahead of a head that cannot, without making the head start later
// than it would under Admit. The head starts at its shadow: the time by
// which enough running jobs end, by `remaining`, for its need to fit;
// what is free then beyond the head's need is the spare. A waiter that
// fits the budget left now starts when its estimate ends by the shadow,
// or when it fits the spare left, whatever its length, and then draws on
// the spare. A running job with no remaining time or a head that never
// fits backfills nothing; a waiter with no estimate takes the spare only.
func Backfill(running, waiting []Ticket, b Budget, remaining, estimate func(Ticket) (float64, bool)) []Ticket {
	out := Admit(running, waiting, b)
	if len(out) == len(waiting) {
		return out
	}
	head := waiting[len(out)]
	type end struct {
		at   float64
		need Budget
	}
	var ends []end
	var usedC, usedM int
	for _, r := range running {
		at, ok := remaining(r)
		if !ok {
			return out
		}
		need := r.Need(b)
		ends = append(ends, end{at, need})
		usedC += need.Cores
		usedM += need.MemMB
	}
	for _, a := range out {
		at, ok := estimate(a)
		if !ok {
			return out
		}
		need := a.Need(b)
		ends = append(ends, end{at, need})
		usedC += need.Cores
		usedM += need.MemMB
	}
	sort.Slice(ends, func(i, j int) bool { return ends[i].at < ends[j].at })
	need := head.Need(b)
	shadow, freeC, freeM := -1.0, b.Cores-usedC, b.MemMB-usedM
	for _, e := range ends {
		freeC += e.need.Cores
		freeM += e.need.MemMB
		if need.Cores <= freeC && need.MemMB <= freeM {
			shadow = e.at
			break
		}
	}
	if shadow < 0 {
		return out
	}
	spareC, spareM := freeC-need.Cores, freeM-need.MemMB
	for _, w := range waiting[len(out)+1:] {
		n := w.Need(b)
		if usedC+n.Cores > b.Cores || usedM+n.MemMB > b.MemMB {
			continue
		}
		if at, ok := estimate(w); !ok || at > shadow {
			if n.Cores > spareC || n.MemMB > spareM {
				continue
			}
			spareC -= n.Cores
			spareM -= n.MemMB
		}
		out = append(out, w)
		usedC += n.Cores
		usedM += n.MemMB
	}
	return out
}
