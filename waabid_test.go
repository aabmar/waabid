package waabid

import (
	"strings"
	"testing"
	"time"
)

func TestWaabIDShape(t *testing.T) {
	for i := 0; i < 1000; i++ {
		id, err := WaabID()
		if err != nil {
			t.Fatalf("WaabID() error: %v", err)
		}
		if len(id) != idSize {
			t.Fatalf("WaabID() length = %d, want %d (got %q)", len(id), idSize, id)
		}
		for _, r := range id {
			if !strings.ContainsRune(alphabet, r) {
				t.Fatalf("WaabID() contains %q, not in alphabet (id %q)", r, id)
			}
		}
	}
}

func TestWaabIDTimePrefixOrdering(t *testing.T) {
	cases := []struct {
		name    string
		earlier uint64
		later   uint64
	}{
		{"adjacent milliseconds", 1_700_000_000_000, 1_700_000_000_001},
		{"hour apart", 1_700_000_000_000, 1_700_000_000_000 + 3_600_000},
		{"near 42-bit overflow", maxTime - 1, maxTime},
	}
	for _, tc := range cases {
		earlier, err := waabIDAt(tc.earlier)
		if err != nil {
			t.Fatalf("%s: waabIDAt(%d): %v", tc.name, tc.earlier, err)
		}
		later, err := waabIDAt(tc.later)
		if err != nil {
			t.Fatalf("%s: waabIDAt(%d): %v", tc.name, tc.later, err)
		}
		pE, pL := earlier[:timeChars], later[:timeChars]
		if pE >= pL {
			t.Errorf("%s: prefix for ts %d (%q) should sort before prefix for ts %d (%q)",
				tc.name, tc.earlier, pE, tc.later, pL)
		}
	}
}

func TestWaabIDSameMillisecondSamePrefix(t *testing.T) {
	ts := uint64(1_700_000_000_000)
	a, err := waabIDAt(ts)
	if err != nil {
		t.Fatalf("waabIDAt(%d): %v", ts, err)
	}
	b, err := waabIDAt(ts)
	if err != nil {
		t.Fatalf("waabIDAt(%d): %v", ts, err)
	}
	if a[:timeChars] != b[:timeChars] {
		t.Errorf("same-millisecond IDs should share a time prefix, got %q vs %q", a[:timeChars], b[:timeChars])
	}
}

func TestWaabIDAtMatchesInternal(t *testing.T) {
	ms := int64(1_700_000_000_000)
	got, err := WaabIDAt(time.UnixMilli(ms))
	if err != nil {
		t.Fatalf("WaabIDAt(%d): %v", ms, err)
	}
	want, err := waabIDAt(uint64(ms))
	if err != nil {
		t.Fatalf("waabIDAt(%d): %v", ms, err)
	}
	if got[:timeChars] != want[:timeChars] {
		t.Errorf("WaabIDAt(%d) time prefix = %q, want %q", ms, got[:timeChars], want[:timeChars])
	}
}

func TestWaabIDAtOrdering(t *testing.T) {
	early, err := WaabIDAt(time.UnixMilli(1_700_000_000_000))
	if err != nil {
		t.Fatal(err)
	}
	late, err := WaabIDAt(time.UnixMilli(1_700_000_000_000 + 3_600_000))
	if err != nil {
		t.Fatal(err)
	}
	if early[:timeChars] >= late[:timeChars] {
		t.Errorf("WaabIDAt(early) prefix %q should sort before WaabIDAt(late) prefix %q",
			early[:timeChars], late[:timeChars])
	}
}

func TestWaabIDAtRejectsOutOfRange(t *testing.T) {
	bad := []time.Time{
		{},                                 // zero value, far before the epoch
		time.UnixMilli(-1),                 // before the epoch
		time.UnixMilli(int64(maxTime) + 1), // beyond the 42-bit range (~2109)
	}
	for _, ts := range bad {
		if _, err := WaabIDAt(ts); err == nil {
			t.Errorf("WaabIDAt(%v) expected error, got nil", ts)
		}
	}
}
