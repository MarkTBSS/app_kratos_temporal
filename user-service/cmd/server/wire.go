//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
	"go.temporal.io/sdk/client"

	"user-service/internal/biz"
	"user-service/internal/conf"
	"user-service/internal/data"
	"user-service/internal/server"
	"user-service/internal/service"
)

func initApp(c *conf.Config, tc client.Client) (*kratos.App, error) {
	wire.Build(
		data.NewUserRepo,
		biz.NewUserUsecase,
		service.NewUserService,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil
}
