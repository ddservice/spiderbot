package services

import (
	"testing"

	"github.com/google/uuid"
)

// TestNullableUUIDCoversTheFKFailure is the guard for the defect that made MobiLocate
// unusable: the zero uuid is syntactically valid and referentially invalid, so an
// insert with no target failed on a foreign key and the error said nothing about the
// missing target.
func TestNullableUUIDCoversTheFKFailure(t *testing.T) {
	if got := nullableUUID(uuid.Nil); got != nil {
		t.Fatalf("uuid.Nil should become NULL, got %v", got)
	}

	id := uuid.New()
	got := nullableUUID(id)
	s, ok := got.(string)
	if !ok {
		t.Fatalf("a real uuid should be returned as a string, got %T", got)
	}
	if s != id.String() {
		t.Fatalf("returned %q, want %q", s, id.String())
	}
}

// TestNullableUUIDNeverZero checks the value actually written is never the zero uuid.
func TestNullableUUIDNeverZero(t *testing.T) {
	zero := uuid.Nil.String()
	if got := nullableUUID(uuid.Nil); got == zero {
		t.Fatal("the zero uuid must not be written to a foreign key column")
	}
}
