package server

import (
	"github.com/webitel/go-service-template/config"
	grpcsrv "github.com/webitel/go-service-template/infra/server/grpc"
	grpchandler "github.com/webitel/go-service-template/internal/handler/grpc"
	"github.com/webitel/go-service-template/internal/service"
	"github.com/webitel/go-service-template/internal/store/postgres"
	"github.com/webitel/webitel-go-kit/infra/discovery"
	"go.uber.org/fx"
)

func NewApp(cfg *config.Config) *fx.App {
	return fx.New(
		fx.Provide(
			func() *config.Config { return cfg },
			ProvideLogger,
			ProvideGrpcServer,
			ProvideSD,
			ProvidePubSub,
		),
		fx.Invoke(func(discovery discovery.DiscoveryProvider) error { return nil }),
		postgres.Module,
		service.Module,
		grpcsrv.Module,
		grpchandler.Module,
	)
}
