package workflow

// Lane is a workflow's validating lane for an item type (ADR-0394 §1): the
// state flai serve pulls an approved item into within its limit, rebases and
// verifies it in once over main, and lands it from.
type Lane struct {
	// State is the lane: a state of the waiting kind with limit: true that
	// the acceptance leaves from.
	State string
	// Approve is the state before the lane, where an item waits for its
	// approval and its turn: review on the template.
	Approve string
	// Enter is the transition that moves an item from Approve into State.
	Enter Transition
}

// Lane is the validating lane of items of type typ, read by its role and
// never by a state's name (ADR-0394 choice 10): the first state, in board
// order, the acceptance leaves from that is of the waiting kind with limit:
// true and that a transition enters from a state ApproveIn gives other than
// itself. A workflow with no such state has no lane, as the baseline has
// none: there the acceptance leaves from the state the item is approved in.
func (w Workflow) Lane(typ string) (Lane, bool) {
	approve := w.ApproveIn(typ)
	for _, name := range w.AcceptFrom(typ) {
		s, _ := w.State(name)
		if s.Kind != KindWaiting || !s.Limit {
			continue
		}
		for _, before := range approve {
			if before == name {
				continue
			}
			if t, ok := w.Find(typ, before, name); ok {
				return Lane{State: name, Approve: before, Enter: t}, true
			}
		}
	}
	return Lane{}, false
}
