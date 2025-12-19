package cmd

import (
	"github.com/webitel/go-service-template/config"
	"go.uber.org/fx"
)

func NewApp(cfg *config.Config) *fx.App {
	return fx.New(
		fx.Provide(
			func() *config.Config { return cfg },
			ProvideLogger,
			ProvideGrpcServer,
			ProvideCluster,
			ProvidePubSub,
		),
		fx.Invoke(
			StartGrpcServer,
		),
	)
}
