// Command waabid prints a single compact, time-ordered ID to stdout.
//
// It is intended for use in shell scripts, for example:
//
//	ID=$(waabid)
package main

import (
	"fmt"
	"os"

	"github.com/aabmar/waabid"
)

func main() {
	id, err := waabid.WaabID()
	if err != nil {
		fmt.Fprintln(os.Stderr, "waabid:", err)
		os.Exit(1)
	}
	fmt.Println(id)
}
