package queue

type Queue[T any] struct {
	ch        chan T
	onceClose chan struct{}
}

func NewQueue[T any](buffer int) *Queue[T] {
	return &Queue[T]{
		ch:        make(chan T, buffer),
		onceClose: make(chan struct{}),
	}
}

func (q *Queue[T]) Enqueue(t T) error {
	q.ch <- t
	return nil
}

func (q *Queue[T]) Chan() <-chan T {
	return q.ch
}

func (q *Queue[T]) Close() {
	select {
	case <-q.onceClose:
	default:
		close(q.ch)
		close(q.onceClose)
	}
}
