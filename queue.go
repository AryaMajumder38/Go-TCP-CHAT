package main

// import (
// 	"fmt"
// 	"iter"
// 	"net"
// 	"sync"
// )

type Queue[T any] struct {
	items []T
	size  int
}

func NewQueue[T any](size int) *Queue[T] {
	return &Queue[T]{
		items: make([]T, 0, size),
		size:  size,
	}
}

func (q *Queue[T]) Enqueue(item T) {
	if len(q.items) >= q.size {
		q.items = q.items[1:] // drop oldest
	}
	q.items = append(q.items, item)
}

func (q *Queue[T]) All() []T {
	return q.items
}
