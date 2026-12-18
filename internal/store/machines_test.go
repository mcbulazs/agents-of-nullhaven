package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMachines(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.UnixMilli(1_700_000_000_000)

	if existed, err := s.PutMachine(ctx, "laptop", []byte("h1"), now); err != nil || existed {
		t.Fatalf("put: %v %v", existed, err)
	}
	m, err := s.MachineByTokenHash(ctx, []byte("h1"))
	if err != nil || m.Name != "laptop" {
		t.Fatalf("lookup: %+v %v", m, err)
	}

	// Rotating replaces the hash.
	if existed, _ := s.PutMachine(ctx, "laptop", []byte("h2"), now); !existed {
		t.Fatal("rotate: want existed")
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("h1")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old hash still works: %v", err)
	}

	// Revoking stops the token; rotating again restores the machine.
	if err := s.RevokeMachine(ctx, "laptop", now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("h2")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoked hash works: %v", err)
	}
	if err := s.RevokeMachine(ctx, "nope", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoke unknown: %v", err)
	}
	s.PutMachine(ctx, "laptop", []byte("h3"), now)
	ms, _ := s.Machines(ctx)
	if len(ms) != 1 || ms[0].Revoked {
		t.Fatalf("machines: %+v", ms)
	}
}
