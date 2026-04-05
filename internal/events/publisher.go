package events

import "context"

type Publisher interface {
	PublishProjectAdded(ctx context.Context, event ProjectAdded) error
}

type NoopPublisher struct{}

func NewNoopPublisher() NoopPublisher {
	return NoopPublisher{}
}

func (NoopPublisher) PublishProjectAdded(context.Context, ProjectAdded) error {
	return nil
}
