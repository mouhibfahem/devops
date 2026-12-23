// Limits that keep the in-memory store from growing until the pod is OOM-killed (peer review on #11).
package main

const (
	maxCards     = 1000    // at most ~8 MB of cards, far below the pod's 128 MiB memory limit
	maxBodyBytes = 8 << 10 // 8 KB is plenty for one flashcard
)

// Full reports whether the store already holds maxCards cards.
// shortcut: checked before Add, so concurrent POSTs can overshoot by a few cards; fine for this API.
func (s *Store) Full() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.cards) >= maxCards
}
