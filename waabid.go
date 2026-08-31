// Package waabid generates compact, time-ordered identifiers.
//
// An ID is 21 characters drawn from a 64-symbol alphabet (6 bits per symbol).
// The first 7 characters encode a Unix timestamp in milliseconds, big-endian,
// so IDs sort in approximate chronological order. The remaining 14 characters
// are cryptographically random.
//
// Ordering is best-effort, not a guarantee: IDs created within the same
// millisecond share an identical prefix and are ordered only by their random
// suffix. The alphabet is ASCII-ordered so that byte-wise string comparison
// matches the encoded value order, which is what makes the time prefix sort
// chronologically.
//
// The 7-character time field holds 42 bits, covering timestamps up to
// 2^42-1 milliseconds after the epoch (~August 2109), comfortably beyond the
// 2050 horizon the format was chosen for.
package waabid

import (
	"crypto/rand"
	"fmt"
	"time"
)

// alphabet is a 64-symbol alphabet in ASCII order (6 bits per symbol).
const alphabet = "-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"

const (
	// idSize is the total number of characters in an ID.
	idSize = 21
	// timeChars encodes a Unix millisecond timestamp; 7 chars × 6 bits = 42 bits.
	timeChars = 7
	// randomChars is the number of trailing random characters.
	randomChars = idSize - timeChars
	// maxTime is the largest representable timestamp in milliseconds since the
	// epoch (2^42 - 1 ms ≈ August 2109).
	maxTime = uint64(1<<(6*timeChars)) - 1
)

// WaabID returns a 21-character ID whose leading characters encode the
// current Unix time in milliseconds, so IDs are roughly ordered by creation
// time.
func WaabID() (string, error) {
	return waabIDAt(uint64(time.Now().UnixMilli()))
}

// WaabIDAt returns a 21-character ID for a specific point in time, using the
// same layout as WaabID. It is intended for backfilling IDs from an existing
// creation time, for example when migrating records that only stored a
// timestamp.
//
// The timestamp is encoded at millisecond resolution and must lie within the
// representable range — 0 to maxTime milliseconds after the epoch (through
// ~August 2109). A pre-epoch, zero, or out-of-range time returns an error
// instead of silently producing an out-of-order or colliding ID.
func WaabIDAt(ts time.Time) (string, error) {
	ms := ts.UnixMilli()
	if ms < 0 || uint64(ms) > maxTime {
		return "", fmt.Errorf(
			"waabid: timestamp %v (unix ms %d) is outside the representable range 0..%d",
			ts, ms, maxTime,
		)
	}
	return waabIDAt(uint64(ms))
}

// waabIDAt builds an ID from a Unix timestamp in milliseconds.
func waabIDAt(ts uint64) (string, error) {
	buf := make([]byte, 0, idSize)

	// Encode the timestamp big-endian so a larger timestamp yields a
	// lexicographically larger prefix.
	for i := timeChars - 1; i >= 0; i-- {
		buf = append(buf, alphabet[(ts>>(6*i))&63])
	}

	random := make([]byte, randomChars)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	for _, b := range random {
		buf = append(buf, alphabet[b&63])
	}

	return string(buf), nil
}
