package main

// This offline example issues compact model-facing identifiers from a salted
// generator, snapshots its position, and resumes it without reissuing IDs.

import (
	"fmt"
	"log"

	"codex_core/modelfacingid"
)

func main() {
	generator, err := modelfacingid.New(42, "msg")
	if err != nil {
		log.Fatalf("new generator: %v", err)
	}
	for i := 0; i < 3; i++ {
		id := generator.Next()
		fmt.Printf("issued %s (ordinal %d)\n", id, id.Ordinal)
	}

	state := generator.Snapshot()
	restored, err := modelfacingid.Restore(state)
	if err != nil {
		log.Fatalf("restore generator: %v", err)
	}
	next := restored.Next()
	fmt.Printf("restored generator issued %s (ordinal %d)\n", next, next.Ordinal)

	replayed, err := state.IDAt(next.Ordinal)
	if err != nil {
		log.Fatalf("replay ordinal %d: %v", next.Ordinal, err)
	}
	fmt.Printf("snapshot replays ordinal %d as %s\n", replayed.Ordinal, replayed)
	fmt.Printf("round trip matches: %t\n", replayed.String() == next.String())
}
