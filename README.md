# WaabID

`waabid` is a tiny standalone Go package for generating **compact, time-ordered identifiers**.

Each ID is 21 characters drawn from a 64-symbol alphabet. The leading characters encode the Unix time in **milliseconds**, so IDs sort in approximate chronological order; the rest is cryptographically random. Think of it as a small, self-contained UUIDv7-style ID with no dependencies beyond the Go standard library.

```go
import "github.com/aabmar/waabid"

id, err := waabid.WaabID() // "1Yj4pKpQRtXk9mN0wZv2yH" (illustrative)
```

Use it anywhere you need short IDs that are roughly ordered by creation time — for example database primary keys, where inserting rows "now" should yield keys that sort near the end when the column is ordered.

## ID layout

An ID is exactly 21 characters:

| Part | Chars | Bits | Content |
| --- | --- | --- | --- |
| Time | 7 | 42 | Big-endian `UnixMilli()` timestamp |
| Random | 14 | 84 | `crypto/rand` suffix |

- **Time (7 chars):** 7 chars × 6 bits = 42 bits. This covers timestamps from the epoch up to `2^42 − 1` ms ≈ **August 2109**, comfortably beyond the 2050 horizon the format was chosen for. Encoding is big-endian and the alphabet is ASCII-ordered, so a larger timestamp always yields a lexicographically larger prefix.
- **Random (14 chars):** 14 crypto-random characters give roughly 84 bits of entropy per ID.

The alphabet is a 64-symbol set in ASCII order so that byte-wise string comparison matches numeric value order:

```
-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz
```

## Ordering semantics

Ordering is **best-effort, not a guarantee**:

- IDs created in different milliseconds sort chronologically by byte comparison (e.g. as `TEXT` in SQLite, or by any plain string sort).
- IDs created within the **same millisecond** share an identical prefix and differ only in the random suffix, so their relative order is arbitrary.
- A future clock or a deliberately backfilled time still sorts by that time.

## API

| Function | Description |
| --- | --- |
| `WaabID() (string, error)` | Returns a 21-char ID for the current time. |
| `WaabIDAt(ts time.Time) (string, error)` | Returns a 21-char ID for a specific time, with range validation. Intended for backfilling old records. |

`WaabIDAt` validates that the timestamp fits the representable range (`0..2^42−1` ms, i.e. pre-epoch through ~August 2109) and returns a descriptive error instead of silently producing an out-of-order or colliding ID from a bad value.

## Usage

### Current time

```go
package main

import (
 "fmt"

 "github.com/aabmar/waabid"
)

func main() {
 id, err := waabid.WaabID()
 if err != nil {
  panic(err)
 }
 fmt.Println(id)
}
```

### Backfilling from a stored timestamp

The package is designed for migrations: replace an existing ID column with time-ordered IDs generated from each row's creation time.

```go
createdAt, err := time.Parse(time.RFC3339, row.CreatedAt) // column stored as RFC3339 text
if err != nil {
 return err
}

newID, err := waabid.WaabIDAt(createdAt)
if err != nil {
 return err
}

// UPDATE the table: add a new_id column, write newID, fix up
// referencing tables, then rename the column/table.
```

A row created later than another will always sort after it, even though the IDs are generated during the migration.

## Command-line tool

The package also ships a tiny CLI that prints a single ID to stdout, for use in shell scripts:

```sh
ID=$(waabid)
echo "created row with id $ID"
```

Build and install it with the provided [`Makefile`](Makefile):

```sh
make build     # compiles cmd/main.go to bin/waabid
make install   # copies bin/waabid to ~/tools/waabid
```

`make install` depends on `make build`, so a single `make install` builds and installs in one step. The binary reads nothing from stdin and takes no flags — it just prints one 21-character ID per invocation.

## Installation

As a Go library:

```bash
go get github.com/aabmar/waabid
```

The module is standalone (`go 1.25`) with no external dependencies.

## Development

```bash
go test ./... -v   # runs the full test suite
```

Tests cover length/alphabet shape, time-prefix ordering (including the `2^42−1` boundary), same-millisecond prefix stability, `WaabIDAt` consistency with the internal encoder, and out-of-range rejection.
