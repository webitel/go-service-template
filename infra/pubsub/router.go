package pubsub

import (
	"context"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

type PublisherFactory interface {
	Build()
}

type SubscriberFactory interface {
	Build()
}

type Broker struct {
	router     *message.Router
	publisher  message.Publisher
	subscriber message.Subscriber
}

func NewBroker(router *message.Router, publisher message.Publisher, subscriber message.Subscriber) (*Broker, error) {
	return &Broker{router: router, publisher: publisher, subscriber: subscriber}, nil
}

func (b *Broker) Logger() watermill.LoggerAdapter {
	return b.router.Logger()
}

func (r *Broker) AddMiddleware(m ...message.HandlerMiddleware) {
	r.router.AddMiddleware(m...)
	return
}
func (r *Broker) AddPublisherDecorators(dec ...message.PublisherDecorator) {
	r.router.AddPublisherDecorators(dec...)
	return
}

func (r *Broker) AddSubscriberDecorators(dec ...message.SubscriberDecorator) {
	r.router.AddSubscriberDecorators(dec...)
	return
}

func (r *Broker) Handlers() map[string]message.HandlerFunc {
	return r.router.Handlers()
}

func (r *Broker) AddHandler(name, subscriberTopic string, publishTopic string, handler message.HandlerFunc) *message.Handler {
	return r.router.AddHandler(name, subscriberTopic, r.subscriber, publishTopic, r.publisher, handler)
}

func (r *Broker) AddConsumerHandler(
	handlerName string,
	subscribeTopic string,
	handlerFunc message.NoPublishHandlerFunc,
) *message.Handler {
	return r.router.AddConsumerHandler(
		handlerName,
		subscribeTopic,
		r.subscriber,
		handlerFunc,
	)
}

func (r *Broker) NewPublisher() message.Subscriber {}

func (r *Broker) Run(ctx context.Context) (err error) {
	return r.router.Run(ctx)
}

func (r *Broker) RunHandlers(ctx context.Context) error {
	return r.router.RunHandlers(ctx)
}

func (r *Broker) AddPlugin(p ...message.RouterPlugin) {
	r.router.AddPlugin(p...)
	return
}

func (r *Broker) Running() chan struct{} {
	return r.router.Running()
}

func (r *Broker) IsRunning() bool {
	return r.router.IsRunning()
}

func (r *Broker) Close() error {
	return r.router.Close()
}

func (r *Broker) IsClosed() bool {
	return r.router.IsClosed()
}
