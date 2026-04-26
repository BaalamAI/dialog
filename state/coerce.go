package state

import "strconv"

// ToForm returns session questions formatted as a numbered list.
func (st *State) ToForm() string {
	qt := ""
	for i, q := range st.Session.Data.Questions {
		qt += strconv.Itoa(i) + ". " + q.Text + "\n \t \t"
	}
	return qt
}

// Any2Bool safely reads a boolean flag from Session.Data.State.
// Returns false if the key is missing, nil, or not a bool.
func (st *State) Any2Bool(field string) bool {
	if st.Session.Data.State == nil {
		return false
	}
	v, ok := st.Session.Data.State[field].(bool)
	return ok && v
}

// State2Bool converts all Session.Data.State values to booleans
// and caches them in flagCache for fast repeated lookups.
func (st *State) State2Bool() {
	if st.flagCache == nil {
		st.flagCache = map[string]bool{}
	}

	for key, val := range st.Session.Data.State {
		switch v := val.(type) {
		case nil:
			st.flagCache[key] = false
		case string:
			st.flagCache[key] = v != ""
		case bool:
			st.flagCache[key] = v
		case int:
			st.flagCache[key] = v != 0
		case int64:
			st.flagCache[key] = v != 0
		case float64:
			st.flagCache[key] = v != 0
		default:
			st.flagCache[key] = true
		}
	}
}

// IsComplete returns true if the "is_complete" flag is set in state.
// Nil-safe across State, Session, and State map.
func (st *State) IsComplete() bool {
	if st == nil || st.Session == nil || st.Session.Data.State == nil {
		return false
	}
	v, _ := st.Session.Data.State["is_complete"].(bool)
	return v
}
