package models

// Note represents a note document from the MongoDB "notes" collection
type Note struct {
	ID   string `json:"id" bson:"_id,omitempty"`
	Note string `json:"note" bson:"note"`
}

