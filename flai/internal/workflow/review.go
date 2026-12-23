package workflow

import "slices"

// The methods here read the roles flai serve's review passes act on, the
// kluster deploys, the forge pass, and the merge queue, from a state's kind
// and a transition's effect, never from a state's name (ADR-0301 §2, §3).

// AcceptFrom are the states the transitions of type typ with the accept
// effect leave from, in board order: where an item waits for its acceptance.
func (w Workflow) AcceptFrom(typ string) []string {
	var from []string
	for _, t := range w.Transitions {
		if t.Takes(typ) && t.HasEffect(EffectAccept) {
			from = append(from, t.From...)
		}
	}
	var out []string
	for _, s := range w.States {
		if slices.Contains(from, s.Name) {
			out = append(out, s.Name)
		}
	}
	return out
}

// AwaitsAcceptance reports whether an item of type typ in state waits for
// its acceptance: whether a transition with the accept effect leaves from
// state.
func (w Workflow) AwaitsAcceptance(typ, state string) bool {
	return state != "" && slices.Contains(w.AcceptFrom(typ), w.canonical(state))
}

// ApproveIn are the states in which an item of type typ waits for its
// acceptance to be approved, in board order: for each state the acceptance
// leaves from, the states of the waiting kind that a transition of type typ
// no agent may make takes into it, or that state itself when none does
// (ADR-0394 §1). The baseline approves and accepts in one state; a
// validating lane, which only flai serve and the operator move a story into,
// approves in review; a waiting state an agent moves stories on from, such as
// a project's own state before review, approves nothing.
func (w Workflow) ApproveIn(typ string) []string {
	agent := Mover{Who: MoverAgent}
	approve := map[string]bool{}
	for _, accept := range w.AcceptFrom(typ) {
		before := false
		for _, t := range w.Transitions {
			if !t.Takes(typ) || t.To != accept || t.Permits(agent) == nil {
				continue
			}
			for _, from := range t.From {
				if from != accept && w.Kind(from) == KindWaiting {
					approve[from], before = true, true
				}
			}
		}
		if !before {
			approve[accept] = true
		}
	}
	var out []string
	for _, s := range w.States {
		if approve[s.Name] {
			out = append(out, s.Name)
		}
	}
	return out
}

// AwaitsApproval reports whether an item of type typ in state waits for its
// acceptance to be approved: whether state is one ApproveIn gives.
func (w Workflow) AwaitsApproval(typ, state string) bool {
	return state != "" && slices.Contains(w.ApproveIn(typ), w.canonical(state))
}

// BeforeLane are the states in which an item of type typ waits before the
// validating lane, in board order (ADR-0401 §1): those ApproveIn gives, and
// those AcceptFrom gives that are not the lane's state. With the baseline,
// which has no lane, that is review, where an item is approved and accepted;
// with a lane after review, review alone. A landing that overlaps a story in
// one of them asks for its rebase and resolve, and flai accept --resolve
// takes a story in one of them.
func (w Workflow) BeforeLane(typ string) []string {
	lane, hasLane := w.Lane(typ)
	in := map[string]bool{}
	for _, s := range w.ApproveIn(typ) {
		in[s] = true
	}
	for _, s := range w.AcceptFrom(typ) {
		if !hasLane || s != lane.State {
			in[s] = true
		}
	}
	var out []string
	for _, s := range w.States {
		if in[s.Name] {
			out = append(out, s.Name)
		}
	}
	return out
}

// WaitsBeforeLane reports whether an item of type typ in state waits before
// the validating lane: whether state is one BeforeLane gives.
func (w Workflow) WaitsBeforeLane(typ, state string) bool {
	return state != "" && slices.Contains(w.BeforeLane(typ), w.canonical(state))
}

// AgentIn are the states in which an item of type typ may have its agent
// running or about to, in board order: those the pull takes it from, and
// those of the active or waiting kind.
func (w Workflow) AgentIn(typ string) []string {
	var pulled []string
	for _, t := range w.Transitions {
		if t.Takes(typ) && t.HasEffect(EffectPull) {
			pulled = append(pulled, t.From...)
		}
	}
	var out []string
	for _, s := range w.States {
		if slices.Contains(pulled, s.Name) || s.Kind == KindActive || s.Kind == KindWaiting {
			out = append(out, s.Name)
		}
	}
	return out
}

// SendBack is the transition of type typ out of state from with the
// send-back effect: where an item flai sends back goes, from review or from
// a state whose runs fail (ADR-0312 §4); its To is the state it takes the
// item to.
func (w Workflow) SendBack(typ, from string) (Transition, bool) {
	for _, t := range w.From(typ, from) {
		if t.HasEffect(EffectSendBack) {
			return t, true
		}
	}
	return Transition{}, false
}

// Gives reports whether the move of an item of type typ from one state to
// the other is a transition that gives effect.
func (w Workflow) Gives(typ, from, to, effect string) bool {
	t, ok := w.Find(typ, from, to)
	return ok && t.HasEffect(effect)
}

// Closed reports whether state closes an item: its kind is accepted or
// cancelled.
func (w Workflow) Closed(state string) bool {
	k := w.Kind(state)
	return k == KindAccepted || k == KindCancelled
}

// Underway reports whether an item in state is pulled and not yet closed:
// its kind is active or waiting.
func (w Workflow) Underway(state string) bool {
	k := w.Kind(state)
	return k == KindActive || k == KindWaiting
}
