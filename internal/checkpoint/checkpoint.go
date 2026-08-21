// Package checkpoint snapshots rollout cursors and dispatch assignments so a
// crash can resume without skipping or double-sending devices.
package checkpoint

// Snapshot is one durable view of the rollout and dispatch state.
type Snapshot struct {
	RolloutCursor map[string]int
	Assigned      map[string]bool
	Recorded      map[string]bool
	Percent       map[string]int
}

// Store keeps the latest snapshot and the history of recorded ones.
type Store struct {
	latest  Snapshot
	history []Snapshot
	limit   int
}

// New creates a checkpoint store keeping up to limit snapshots.
func New(limit int) *Store {
	return &Store{
		latest: emptySnapshot(),
		limit:  limit,
	}
}

func emptySnapshot() Snapshot {
	return Snapshot{
		RolloutCursor: make(map[string]int),
		Assigned:      make(map[string]bool),
		Recorded:      make(map[string]bool),
		Percent:       make(map[string]int),
	}
}

// Record stores a new snapshot as the latest state.
func (s *Store) Record(snapshot Snapshot) {
	normalized := normalize(snapshot)
	s.latest = normalized
	s.history = append(s.history, normalized)
	if s.limit > 0 && len(s.history) > s.limit {
		s.history = s.history[len(s.history)-s.limit:]
	}
}

// Latest returns the most recent snapshot.
func (s *Store) Latest() Snapshot {
	return normalize(s.latest)
}

// Restore returns the snapshot recorded before the given index; index 0 is
// the latest. Recovery uses this to resume a rollout.
func (s *Store) Restore(index int) Snapshot {
	if len(s.history) == 0 {
		return emptySnapshot()
	}
	if index <= 0 || index > len(s.history) {
		return normalize(s.history[len(s.history)-1])
	}
	return normalize(s.history[len(s.history)-index])
}

// Count returns how many snapshots are retained.
func (s *Store) Count() int {
	return len(s.history)
}

// MarkAssigned records that a device received a dispatch assignment.
func (s *Store) MarkAssigned(deviceID string) {
	if s.latest.Assigned == nil {
		s.latest = emptySnapshot()
	}
	s.latest.Assigned[deviceID] = true
}

// MarkRecorded records that a dispatch checkpoint was written for a device.
func (s *Store) MarkRecorded(deviceID string) {
	if s.latest.Recorded == nil {
		s.latest = emptySnapshot()
	}
	s.latest.Recorded[deviceID] = true
}

// Assigned reports whether a device was assigned in the latest snapshot.
func (s *Store) Assigned(deviceID string) bool {
	return s.latest.Assigned[deviceID]
}

// Recorded reports whether a device was checkpoint-recorded.
func (s *Store) Recorded(deviceID string) bool {
	return s.latest.Recorded[deviceID]
}

func normalize(snapshot Snapshot) Snapshot {
	result := emptySnapshot()
	for key, value := range snapshot.RolloutCursor {
		result.RolloutCursor[key] = value
	}
	for key, value := range snapshot.Assigned {
		result.Assigned[key] = value
	}
	for key, value := range snapshot.Recorded {
		result.Recorded[key] = value
	}
	for key, value := range snapshot.Percent {
		result.Percent[key] = value
	}
	return result
}
