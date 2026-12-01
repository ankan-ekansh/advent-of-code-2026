package pq

import "container/heap"

// internalHeap implements heap.Interface using generics
type internalHeap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func (h internalHeap[T]) Len() int {
	return len(h.items)
}
func (h internalHeap[T]) Less(i, j int) bool {
	return h.less(h.items[i], h.items[j])
}
func (h internalHeap[T]) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *internalHeap[T]) Push(x any) {
	h.items = append(h.items, x.(T))
}

func (h *internalHeap[T]) Pop() any {
	old := h.items
	n := len(old)
	item := old[n-1]
	var zero T
	old[n-1] = zero
	h.items = old[:n-1]
	return item
}

// PriorityQueue is a generic, type-safe priority queue.
type PriorityQueue[T any] struct {
	h *internalHeap[T]
}

// New initializes a PriorityQueue with a custom comparator function.
func New[T any](less func(a, b T) bool) *PriorityQueue[T] {
	h := &internalHeap[T]{less: less}
	heap.Init(h)
	return &PriorityQueue[T]{h: h}
}

func (q *PriorityQueue[T]) Push(item T) {
	heap.Push(q.h, item)
}
func (q *PriorityQueue[T]) Pop() T {
	return heap.Pop(q.h).(T)
}
func (q *PriorityQueue[T]) Len() int {
	return q.h.Len()
}
