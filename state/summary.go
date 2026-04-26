package state

import (
	"fmt"
	"sort"
	"strings"
)

// KeysToRemember lists user-data fields persisted across sessions as memory.
var KeysToRemember = []string{
	"nit",
	"phone",
	"email",
	"delivery_address",
	"address",
	"country",
	"department",
	"municipality",
	"crop",
	"crop_size",
	"product_recipient",
	"userName",
	KeyCurrentProducts,
	KeyOrder,
	KeyCurrency,
	KeyTotalAmount,
	KeyPreferredPaymentMethod,
	KeyLastProductsPurchased,
	KeyCropProgram,
}

// allowedMemoryKeys is pre-computed from KeysToRemember for O(1) lookups.
var allowedMemoryKeys = func() map[string]bool {
	m := make(map[string]bool, len(KeysToRemember))
	for _, k := range KeysToRemember {
		m[k] = true
	}
	return m
}()

// GetStateSummary returns a formatted string of all state flags,
// excluding internal rule_* keys. Keys are sorted for deterministic LLM prompts.
func (st *State) GetStateSummary() string {
	var b strings.Builder
	b.WriteString("\n \t \t")
	if st.SenderID != "" && st.Channel == "whatsapp" {
		fmt.Fprintf(&b, "user_phone: %s\n \t \t", st.SenderID)
	}
	keys := make([]string, 0, len(st.Session.Data.State))
	for key := range st.Session.Data.State {
		if !strings.HasPrefix(key, "rule_") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "%s: %v\n \t \t", key, st.Session.Data.State[key])
	}
	return b.String()
}

// GetMemorySummary returns a formatted string of persistent user memory,
// filtered to only [KeysToRemember] and excluding rule_* keys.
// Keys are sorted for deterministic LLM prompts.
func (st *State) GetMemorySummary() string {
	var b strings.Builder
	b.WriteString("\n \t \t")
	keys := make([]string, 0, len(st.Session.Data.Memory))
	for key := range st.Session.Data.Memory {
		if !strings.HasPrefix(key, "rule_") && allowedMemoryKeys[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "%s: %v\n \t \t", key, st.Session.Data.Memory[key])
	}
	return b.String()
}

// GetConversationHistory returns all session messages formatted as
// "role: text" lines, prefixed with a header.
func (st *State) GetConversationHistory() string {
	var b strings.Builder
	b.WriteString("# Historia de la conversación: \n")
	for _, msg := range st.Session.Data.Messages {
		b.WriteString(msg.Role)
		b.WriteString(": ")
		b.WriteString(msg.Text)
		b.WriteByte('\n')
	}
	return b.String()
}
