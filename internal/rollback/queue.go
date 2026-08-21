package rollback

import (
	"sort"

	"example.com/firmware/internal/model"
)

// Job is one pending rollback of a device.
type Job struct {
	DeviceID string
	Target   string
	Attempts int
	Done     bool
}

// Queue holds the pending rollback jobs.
type Queue struct {
	jobs map[string]*Job
}

// NewQueue creates an empty rollback queue.
func NewQueue() *Queue {
	return &Queue{jobs: make(map[string]*Job)}
}

// Enqueue adds a device to the rollback queue.
func (q *Queue) Enqueue(device *model.Device) {
	job, ok := q.jobs[device.ID]
	if !ok {
		job = &Job{DeviceID: device.ID, Target: device.TargetVersion}
		q.jobs[device.ID] = job
	}
	job.Attempts++
	job.Done = false
}

// Pending returns the jobs that are not done, sorted by device id.
func (q *Queue) Pending() []Job {
	ids := make([]string, 0)
	for id, job := range q.jobs {
		if !job.Done {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	result := make([]Job, 0, len(ids))
	for _, id := range ids {
		result = append(result, *q.jobs[id])
	}
	return result
}

// MarkDone completes one job.
func (q *Queue) MarkDone(deviceID string) {
	if job, ok := q.jobs[deviceID]; ok {
		job.Done = true
	}
}

// Size returns the number of queued jobs.
func (q *Queue) Size() int {
	return len(q.jobs)
}

// Attempts returns how many attempts a device has.
func (q *Queue) Attempts(deviceID string) int {
	job, ok := q.jobs[deviceID]
	if !ok {
		return 0
	}
	return job.Attempts
}
