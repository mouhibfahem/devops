package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestCardLimit(t *testing.T) {
	s := NewStore()
	for len(s.List("")) < maxCards {
		s.Add(Card{Question: "Q?", Answer: "A"})
	}
	if w := do(t, s, http.MethodPost, "/cards", `{"question":"Q?","answer":"A"}`); w.Code != http.StatusInsufficientStorage {
		t.Fatalf("expected 507 when the store is full, got %d", w.Code)
	}
	s.Delete(1)
	if w := do(t, s, http.MethodPost, "/cards", `{"question":"Q?","answer":"A"}`); w.Code != http.StatusCreated {
		t.Fatalf("expected 201 once a card is deleted, got %d", w.Code)
	}
}

func TestBodyLimit(t *testing.T) {
	body := `{"question":"Q?","answer":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	if w := do(t, NewStore(), http.MethodPost, "/cards", body); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for a body over %d bytes, got %d", maxBodyBytes, w.Code)
	}
}
