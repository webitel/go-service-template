package pubsub

import (
	"errors"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/webitel/go-service-template/infra/pubsub/factory"
)

type PubSub struct {
	Router  *message.Router
	Factory factory.Factory
}

func NewPubSub(router *message.Router, factory factory.Factory) (*PubSub, error) {
	if router == nil {
		return nil, errors.New("router is required")
	}
	if factory == nil {
		return nil, errors.New("factory is required")
	}
	return &PubSub{
		Router:  router,
		Factory: factory,
	}, nil
}

func (p *PubSub) GetRouter() *message.Router {
	return p.Router
}
func (p *PubSub) GetFactory() factory.Factory {
	return p.Factory
}
