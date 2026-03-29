package main

import (
	"testing"
)

func TestQueueEnqueue(t *testing.T) {
	q := NewQueue[string](3)

	q.Enqueue("msg1")
	q.Enqueue("msg2")
	q.Enqueue("msg3")

	all := q.All()
	if len(all) != 3 {
		t.Errorf("expected 3 items, got %d", len(all))
	}
}

func TestQueueDropsOldest(t *testing.T) {
	q := NewQueue[string](3)

	q.Enqueue("msg1")
	q.Enqueue("msg2")
	q.Enqueue("msg3")
	q.Enqueue("msg4") // should drop msg1

	all := q.All()

	if all[0] != "msg2" {
		t.Errorf("expected msg2 as oldest, got %s", all[0])
	}
	if all[2] != "msg4" {
		t.Errorf("expected msg4 as newest, got %s", all[2])
	}
}

func TestQueueEmpty(t *testing.T) {
	q := NewQueue[string](3)

	all := q.All()
	if len(all) != 0 {
		t.Errorf("expected empty queue, got %d items", len(all))
	}
}

func TestQueueWorksWithInts(t *testing.T) {
	q := NewQueue[int](2)

	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3) // drops 1

	all := q.All()
	if all[0] != 2 {
		t.Errorf("expected 2, got %d", all[0])
	}
}
