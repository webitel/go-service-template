package pubsub

import (
	"errors"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/webitel/go-service-template/infra/pubsub/factory"
)

type PubSub interface {
	GetRouter() *message.Router
	GetFactory() factory.Factory
}

type DefaultPubSub struct {
	router  *message.Router
	factory factory.Factory
}

func NewDefaultPubSub(router *message.Router, factory factory.Factory) (PubSub, error) {
	if router == nil {
		return nil, errors.New("router is required")
	}
	if factory == nil {
		return nil, errors.New("factory is required")
	}
	return &DefaultPubSub{
		router:  router,
		factory: factory,
	}, nil
}

func (p *DefaultPubSub) GetRouter() *message.Router {
	return p.router
}
func (p *DefaultPubSub) GetFactory() factory.Factory {
	return p.factory
}
