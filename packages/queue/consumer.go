package queue

// Consumer receives jobs from a queue.
type Consumer interface {
	Consume() ([]byte, error)
}
