package fsm

import (
	"context"
	"errors"
	"testing"
)

func TestCurrentAndReset(t *testing.T) {
	states := initialUserStateStorage()
	f := New[string, int]("start", nil, WithUserStateStorage[string, int](states))
	check := func(userID int64, want StateID) {
		t.Helper()
		if got, err := f.Current(userID); err != nil || got != want {
			t.Fatalf("Current(%d) = %q, %v; want %q, nil", userID, got, err, want)
		}
	}

	check(1, "start")
	if exists, err := states.Exists(1); err != nil || exists {
		t.Fatalf("Current wrote to storage: Exists(1) = %t, %v", exists, err)
	}
	if err := f.Transition(context.Background(), 1, "next"); err != nil {
		t.Fatal(err)
	}
	check(1, "next")
	check(2, "start")
	if err := f.Reset(1); err != nil {
		t.Fatal(err)
	}
	check(1, "start")
}

type interleavedStore struct {
	UserStateStorage
	afterLookup func()
}

func (s *interleavedStore) Exists(userID int64) (bool, error) {
	exists, err := s.UserStateStorage.Exists(userID)
	if s.afterLookup != nil {
		s.afterLookup()
	}
	return exists, err
}

func TestCurrentPreservesConcurrentTransition(t *testing.T) {
	states := &interleavedStore{UserStateStorage: initialUserStateStorage()}
	f := New[string, int]("start", nil, WithUserStateStorage[string, int](states))

	// Complete a transition after the lookup saw no state but before Current returns.
	states.afterLookup = func() {
		if err := f.Transition(context.Background(), 1, "next"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.Current(1); err != nil {
		t.Fatal(err)
	}
	states.afterLookup = nil
	if got, err := f.Current(1); err != nil || got != "next" {
		t.Fatalf("Current after transition = %q, %v; want next, nil", got, err)
	}
}

func TestGetMissingKeyAndZeroValue(t *testing.T) {
	f := New[string, int]("start", nil)
	checkMissing := func(key string) {
		t.Helper()
		if _, err := f.Get(1, key); !errors.Is(err, ErrNoUserData) {
			t.Fatalf("Get(1, %q) error = %v; want ErrNoUserData", key, err)
		}
	}

	checkMissing("count")
	if err := f.Set(1, "count", 0); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Get(1, "count"); err != nil || got != 0 {
		t.Fatalf("Get stored zero = %d, %v; want 0, nil", got, err)
	}
	checkMissing("other")
	if err := f.Delete(1, "count"); err != nil {
		t.Fatal(err)
	}
	checkMissing("count")
}
