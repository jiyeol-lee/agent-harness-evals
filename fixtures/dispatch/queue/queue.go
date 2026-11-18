package queue

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	leaseDuration = time.Minute
	maxAttempts   = 3
)

var (
	ErrEmpty = errors.New("no ready jobs")
	ErrLease = errors.New("invalid or expired lease")
)

type Queue struct {
	jobs []job
}

type job struct {
	Name     string    `json:"queue"`
	ID       string    `json:"id"`
	Attempts int       `json:"attempts"`
	Deadline time.Time `json:"deadline"`
	Done     bool      `json:"done"`
}

func (j job) leased(now time.Time) bool {
	return !j.Deadline.IsZero() && now.Before(j.Deadline)
}

func (j job) ready(now time.Time) bool {
	return !j.Done && j.Attempts < maxAttempts && !j.leased(now)
}

func (j job) token() string {
	return fmt.Sprintf("%s:%d", j.ID, j.Attempts)
}

func (q *Queue) Enqueue(name, id string) error {
	if name == "" || id == "" || strings.ContainsAny(id, ":\r\n") {
		return errors.New("expected a queue and a job ID without colons or line breaks")
	}
	for _, j := range q.jobs {
		if j.ID == id {
			return fmt.Errorf("duplicate job ID %q", id)
		}
	}
	q.jobs = append(q.jobs, job{Name: name, ID: id})
	return nil
}

func (q *Queue) Count(name string, now time.Time) int {
	count := 0
	for _, j := range q.jobs {
		if j.Name == name && j.ready(now) {
			count++
		}
	}
	return count
}

func (q *Queue) Claim(name string, now time.Time) (string, error) {
	for i := range q.jobs {
		j := &q.jobs[i]
		if j.Name == name && j.ready(now) {
			j.Attempts++
			j.Deadline = now.Add(leaseDuration)
			return j.token(), nil
		}
	}
	return "", ErrEmpty
}

func (q *Queue) Ack(token string, now time.Time) error {
	return q.finish(token, now, true)
}

func (q *Queue) Release(token string, now time.Time) error {
	return q.finish(token, now, false)
}

func (q *Queue) finish(token string, now time.Time, done bool) error {
	for i := range q.jobs {
		j := &q.jobs[i]
		if j.leased(now) && j.token() == token {
			j.Deadline = time.Time{}
			j.Done = done
			return nil
		}
	}
	return ErrLease
}
