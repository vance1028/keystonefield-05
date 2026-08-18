package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Site ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["site"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["site"] = "changed"
	if labels[" Site "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
