package session

// Message represents a single chat turn in a session.
type Message struct {
	Role string `json:"role" bson:"role"`
	Text string `json:"text" bson:"text"`
}

// TaskTracking records the lifecycle of an async task tied to a session.
type TaskTracking struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Category    string `json:"category"`
}

// FieldType is the canonical schema-field type used in [Question.Type] and
// [CaptureState.Type]. Values follow the JSON Schema vocabulary
// ("STRING"/"NUMBER"/"INTEGER"/"BOOLEAN"/"ARRAY"/"OBJECT") so callers can
// translate to any LLM provider's enum at the boundary.
type FieldType = string

const (
	FieldTypeString  FieldType = "STRING"
	FieldTypeNumber  FieldType = "NUMBER"
	FieldTypeInteger FieldType = "INTEGER"
	FieldTypeBoolean FieldType = "BOOLEAN"
	FieldTypeArray   FieldType = "ARRAY"
	FieldTypeObject  FieldType = "OBJECT"
)

// Question describes a form question persisted in the session.
type Question struct {
	ID          string
	Text        string
	Group       string // logical grouping (e.g., "basic", "business", "complete")
	Priority    int    // ordering priority (lower = first)
	Required    bool   // is this question mandatory?
	Active      bool
	Type        FieldType
	Answer      any
	Description string
	Step        int32
}

// CaptureState describes a single capture-schema field for the LLM extractor.
type CaptureState struct {
	Type        FieldType
	Description string
}

// Data is the full set of fields persisted to the underlying [Store] for
// one conversation. Marshaled as JSON.
type Data struct {
	ID            string                            `json:"id"`
	OrgID         string                            `json:"orgID"`
	IsAgentActive bool                              `json:"isAgentActive"`
	Messages      []Message                         `json:"messages"`
	State         map[string]any                    `json:"state"`
	Memory        map[string]any                    `json:"oldState"`
	Questions     []Question                        `json:"questions"`
	Capture       map[int32]map[string]CaptureState `json:"capture"`
	Step          int32                             `json:"step"`
	Tasks         map[string]TaskTracking           `json:"tasks"`
	Version       int64                             `json:"version"`
}
