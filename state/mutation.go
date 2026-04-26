package state

// Step constants for ChangeStep.
const (
	StepPaymentLink int32 = 10
	StepTransfer    int32 = 2
)

// MutateState evaluates declarative rules against the current state.
// Each rule key becomes true only if all its dependency keys are truthy.
// Always resets [KeyIsComplete] to false.
func (st *State) MutateState(rules map[string][]string) {
	st.State2Bool()
	for ruleKey, deps := range rules {
		ok := true
		for _, dep := range deps {
			ok = ok && st.flagCache[dep]
			if !ok {
				break
			}
		}
		st.Session.Data.State[ruleKey] = ok
		st.flagCache[ruleKey] = ok
	}
	st.Session.Data.State["is_complete"] = false
}

// ChangeStep advances the form step counter.
// payment_link forces step 10; transfer/effective forces step 2.
func (st *State) ChangeStep() {
	st.Session.Data.Step += 1
	if st.Any2Bool("payment_link") {
		st.Session.Data.Step = StepPaymentLink
	} else if st.Any2Bool("transfer") || st.Any2Bool("effective") {
		st.Session.Data.Step = StepTransfer
	}
}

// UpdateState merges new values into Session.Data.State.
// Existing non-nil, non-empty values are NOT overwritten.
func (st *State) UpdateState(state map[string]any) {
	if st.Session.Data.State == nil {
		st.Session.Data.State = map[string]any{}
	}
	for key, value := range state {
		val := st.Session.Data.State[key]
		if val == nil || val == "" {
			st.Session.Data.State[key] = value
		}
	}
}

// UpdateQuestions sets Active=true for questions matching the current step
// that have not yet been answered (i.e., their ID is not truthy in state).
func (st *State) UpdateQuestions() {
	st.State2Bool()

	for i := range st.Session.Data.Questions {
		q := &st.Session.Data.Questions[i]
		answered := st.flagCache[q.ID]
		q.Active = (q.Step == st.Session.Data.Step) && !answered
	}
}
