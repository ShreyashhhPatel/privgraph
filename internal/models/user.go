package models

type Profile struct {
	Age        int    `json:"age,omitempty"`
	Profession string `json:"profession,omitempty"`
	Location   string `json:"location,omitempty"`
}

type Health struct {
	BP         int      `json:"bp,omitempty"`
	Conditions []string `json:"conditions,omitempty"`
}

type Portfolio struct {
	NetWorth float64 `json:"net_worth,omitempty"`
	Risk     int     `json:"risk,omitempty"`
}

type User struct {
	UserID    string     `json:"user_id"`
	Profile   *Profile   `json:"profile,omitempty"`
	Health    *Health    `json:"health,omitempty"`
	Portfolio *Portfolio `json:"portfolio,omitempty"`
}

// EncryptedFields lists fields that get field-level AES-GCM encryption
// before being placed in any non-vector store. Vector metadata never includes
// these in plaintext.
var EncryptedFields = []string{"health", "portfolio"}
