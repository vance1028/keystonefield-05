package domain

import (
	"errors"
	"testing"
)

func TestBatchAddsSamplesWithoutSharingSlice(t *testing.T) {
	b := Batch{Code: "B-1", Method: "water-ph", Capacity: 3, Samples: []string{"s1"}}
	updated, err := b.AddSamples([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.Samples[0] = "changed"
	if b.Samples[0] != "s1" {
		t.Fatal("batch input slice was polluted")
	}
	if len(updated.Samples) != 2 {
		t.Fatalf("samples = %v", updated.Samples)
	}
}

func TestBatchRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := Batch{Code: "B-1", Method: "water-ph", Capacity: 2, Samples: []string{"s1"}}
	if _, err := b.AddSamples([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddSamples([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestBatchValidation(t *testing.T) {
	if err := (Batch{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Batch{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
