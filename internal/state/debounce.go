package state

import "github.com/hafio/solace-proxy/internal/model"

// Debounce is the debounced state of one node (R10, design 4.4): the
// verdict, the rise count and the fall run. Outside ACTIVE the fall run
// counts consecutive U samples.
type Debounce struct {
	Verdict model.Verdict
	// Rise counts the A samples of the running rise run.
	Rise int
	// FallRun is the length of the run of consecutive N or U samples.
	FallRun int
	// FallHasN is true when the fall run holds an N.
	FallHasN bool
}

// NewDebounce returns the state every node starts in: UNKNOWN (R10).
func NewDebounce() Debounce {
	return Debounce{Verdict: model.VerdictUnknown}
}

// Next applies one sample (R10, R11) and returns the new state. rise and fall
// are the values in force for this sample: runs are kept across a reload and
// judged against the new values at the next sample (E38).
func (d Debounce) Next(s model.NodeSample, rise, fall int) Debounce {
	switch s.Sample {
	case model.SampleX:
		// R11: an X marks the node EXCLUDED until an answer shows Primary or
		// Backup.
		return Debounce{Verdict: model.VerdictExcluded}
	case model.SampleA:
		if d.Verdict == model.VerdictExcluded {
			// R10, O5 item 23: a node leaving EXCLUDED becomes UNKNOWN and the
			// answer that ends the exclusion counts as its first sample.
			d = NewDebounce()
		}
		// An A ends a run of N or U samples.
		d.FallRun, d.FallHasN = 0, false
		if d.Verdict == model.VerdictActive {
			return d
		}
		// R10 rise: `rise` samples A, with nothing between them but pending.
		d.Rise++
		if d.Rise >= rise {
			d.Verdict = model.VerdictActive
		}
		return d
	case model.SampleN:
		if d.Verdict == model.VerdictActive {
			// R10 fall: from ACTIVE, `fall` consecutive N or U samples leave
			// it, to NOT_ACTIVE when any of them was N.
			d.FallRun++
			d.FallHasN = true
			if d.FallRun < fall {
				return d
			}
		}
		// R10: outside ACTIVE an N sets NOT_ACTIVE at once (also for a node
		// leaving EXCLUDED on this answer); an N resets the rise count.
		return Debounce{Verdict: model.VerdictNotActive}
	default:
		// U: pending, a failure, or no attempt.
		if d.Verdict == model.VerdictExcluded {
			// R11: only an answer that shows Primary or Backup ends the
			// exclusion.
			return d
		}
		if !IsPending(s) {
			// R10, O5 items 2 and 22: a failure or a round without an attempt
			// resets the rise count; pending does not.
			d.Rise = 0
		}
		// R10, O5 item 21: pending counts toward the fall run.
		d.FallRun++
		if d.FallRun < fall {
			return d
		}
		if d.Verdict == model.VerdictActive {
			if d.FallHasN {
				return Debounce{Verdict: model.VerdictNotActive}
			}
			// Every sample of the fall window was U: UNKNOWN (the hold of R14
			// starts here).
			return NewDebounce()
		}
		// R10: outside ACTIVE, `fall` consecutive U samples set UNKNOWN.
		d.Verdict = model.VerdictUnknown
		return d
	}
}
