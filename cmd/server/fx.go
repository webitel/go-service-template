package server

import (
	"github.com/webitel/go-service-template/infra/pubsub"
	"github.com/webitel/go-service-template/infra/tls"
	"go.uber.org/fx"

	"github.com/webitel/webitel-go-kit/infra/discovery"

	"github.com/webitel/go-service-template/config"
	grpcsrv "github.com/webitel/go-service-template/infra/server/grpc"
	grpchandler "github.com/webitel/go-service-template/internal/handler/grpc"
	"github.com/webitel/go-service-template/internal/service"
	"github.com/webitel/go-service-template/internal/store/postgres"
)

func NewApp(cfg *config.Config) *fx.App {
	return fx.New(
		fx.Provide(
			func() *config.Config { return cfg },
			ProvideLogger,
			ProvideSD,
		),
		fx.Invoke(func(discovery discovery.DiscoveryProvider) error { return nil }),

		pubsub.Module,
		tls.Module,
		postgres.Module,
		service.Module,
		grpcsrv.Module,
		grpchandler.Module,
	)
}
