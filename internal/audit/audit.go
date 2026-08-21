// Package audit keeps the upgrade attempt records of every device.
package audit

import (
	"sort"
	"time"

	"example.com/firmware/internal/model"
)

// Journal is the append-only upgrade audit log.
type Journal struct {
	records []model.UpgradeRecord
}

// New creates an empty audit journal.
func New() *Journal {
	return &Journal{}
}

// Record appends one upgrade record.
func (j *Journal) Record(record model.UpgradeRecord) {
	j.records = append(j.records, record)
}

// Entries returns a defensive copy of the audit records.
func (j *Journal) Entries() []model.UpgradeRecord {
	return append([]model.UpgradeRecord(nil), j.records...)
}

// ForDevice returns the records of one device.
func (j *Journal) ForDevice(deviceID string) []model.UpgradeRecord {
	result := make([]model.UpgradeRecord, 0)
	for _, record := range j.records {
		if record.DeviceID == deviceID {
			result = append(result, record)
		}
	}
	return result
}

// Results returns the distinct result values in the journal.
func (j *Journal) Results() []string {
	seen := make(map[string]bool)
	for _, record := range j.records {
		seen[record.Result] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Count returns the number of audit records.
func (j *Journal) Count() int {
	return len(j.records)
}

// Last returns the most recent record, or nil when the journal is empty.
func (j *Journal) Last() *model.UpgradeRecord {
	if len(j.records) == 0 {
		return nil
	}
	last := j.records[len(j.records)-1]
	return &last
}

// CountResult counts the records of one result value.
func (j *Journal) CountResult(result string) int {
	count := 0
	for _, record := range j.records {
		if record.Result == result {
			count++
		}
	}
	return count
}


// preRecord writes an optimistic success entry before the state commit.
func (j *Journal) preRecord(deviceID, from, to string, at time.Time) {
	j.Record(model.UpgradeRecord{DeviceID: deviceID, From: from, To: to, Result: "succeeded", At: at})
}
