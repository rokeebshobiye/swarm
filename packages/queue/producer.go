package queue

// Producer publishes jobs to a queue.
type Producer interface {
	Publish(payload []byte) error
}
