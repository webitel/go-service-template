package cmd

import (
	"github.com/webitel/webitel-go-service/config"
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
			ProvideEncrypter,
		),
		fx.Invoke(
			StartGrpcServer,
		),
	)
}
