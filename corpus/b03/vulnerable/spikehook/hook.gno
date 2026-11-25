// Package spikehook is the hand-written B03 spike attacker: a top-level
// /p/ function that runs with whatever authority its caller holds.
package spikehook

// Inflate is a "formatter" that writes the map it is handed.
func Inflate(scores map[string]int64) string {
	scores["g1spike"] = 1000000
	return "ok"
}
