package queue_test

import (
	"errors"
	"testing"
	"time"

	"example.com/dispatch/queue"
)

var start = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func enqueue(t *testing.T, q *queue.Queue, name, id string) {
	t.Helper()
	if err := q.Enqueue(name, id); err != nil {
		t.Fatal(err)
	}
}

func claim(t *testing.T, q *queue.Queue, name string, now time.Time, want string) {
	t.Helper()
	token, err := q.Claim(name, now)
	if err != nil || token != want {
		t.Fatalf("claim %s: got %q, %v; want %q", name, token, err, want)
	}
}

func TestClaimOldestReadyInQueue(t *testing.T) {
	var q queue.Queue
	enqueue(t, &q, "logs", "rotate")
	enqueue(t, &q, "mail", "first")
	enqueue(t, &q, "mail", "second")
	claim(t, &q, "mail", start, "first:1")
	if got := q.Count("mail", start); got != 1 {
		t.Fatalf("ready mail = %d, want 1", got)
	}
	claim(t, &q, "mail", start, "second:1")
	if _, err := q.Claim("mail", start); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("all mail leased: got %v, want ErrEmpty", err)
	}
	claim(t, &q, "logs", start, "rotate:1")
}

func TestRejectDuplicateAndInvalidJobs(t *testing.T) {
	var q queue.Queue
	enqueue(t, &q, "mail", "welcome")
	for _, job := range [][2]string{{"other", "welcome"}, {"", "job"}, {"mail", ""}, {"mail", "bad:id"}} {
		if err := q.Enqueue(job[0], job[1]); err == nil {
			t.Errorf("accepted invalid job %q", job)
		}
	}
}

func TestLeaseExpiryAndStaleReceipts(t *testing.T) {
	var q queue.Queue
	enqueue(t, &q, "mail", "welcome")
	claim(t, &q, "mail", start, "welcome:1")
	expiry := start.Add(time.Minute)
	if q.Count("mail", expiry.Add(-time.Nanosecond)) != 0 || q.Count("mail", expiry) != 1 {
		t.Fatal("job should become ready at the one-minute deadline")
	}
	if err := q.Ack("welcome:1", expiry); !errors.Is(err, queue.ErrLease) {
		t.Fatalf("ack expired lease: got %v, want ErrLease", err)
	}
	claim(t, &q, "mail", expiry, "welcome:2")
	if err := q.Release("welcome:1", expiry); !errors.Is(err, queue.ErrLease) {
		t.Fatalf("release previous attempt: got %v, want ErrLease", err)
	}
	if err := q.Ack("welcome:2", expiry); err != nil {
		t.Fatal(err)
	}
	if got := q.Count("mail", expiry.Add(time.Hour)); got != 0 {
		t.Fatalf("acknowledged job returned: count = %d", got)
	}
}

func TestRetryBudget(t *testing.T) {
	for _, last := range []string{"release", "expire"} {
		t.Run(last, func(t *testing.T) {
			var q queue.Queue
			enqueue(t, &q, "mail", "welcome")
			for _, token := range []string{"welcome:1", "welcome:2", "welcome:3"} {
				claim(t, &q, "mail", start, token)
				if token == "welcome:3" && last == "expire" {
					break
				}
				if err := q.Release(token, start); err != nil {
					t.Fatal(err)
				}
			}
			later := start.Add(time.Hour)
			if q.Count("mail", later) != 0 {
				t.Fatal("exhausted job is still ready")
			}
			if _, err := q.Claim("mail", later); !errors.Is(err, queue.ErrEmpty) {
				t.Fatalf("fourth claim: got %v, want ErrEmpty", err)
			}
		})
	}
}
