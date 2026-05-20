package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNormalizeUsername(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"already lowercase", "alice", "alice"},
		{"mixed case", "Alice", "alice"},
		{"uppercase", "ALICE", "alice"},
		{"leading spaces", " alice", "alice"},
		{"trailing spaces", "alice ", "alice"},
		{"both spaces", " alice ", "alice"},
		{"mixed case and spaces", " Alice ", "alice"},
		{"empty after trim", "   ", ""},
		{"unicode lower", "Élodie", "élodie"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeUsername(tt.input)
			if got != tt.expected {
				t.Errorf("NormalizeUsername(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestUserJSONOmitsPassword(t *testing.T) {
	u := User{
		ID:        1,
		Username:  "alice",
		Password:  "bcrypt-digest-must-not-leak",
		CreatedAt: time.Unix(1000, 0).UTC(),
		UpdatedAt: time.Unix(2000, 0).UTC(),
	}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["password"]; ok {
		t.Fatalf("password field must not appear in JSON: %s", string(b))
	}
	if m["username"] != "alice" {
		t.Fatalf("username: got %v", m["username"])
	}
}
