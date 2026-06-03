//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"policy-service/internal/biz"
	"policy-service/internal/conf"
	"policy-service/internal/data"
	"policy-service/internal/server"
	"policy-service/internal/service"
)

func initApp(c *conf.Config) (*kratos.App, error) {
	wire.Build(
		data.NewPolicyRepo,
		biz.NewPolicyUsecase,
		service.NewPolicyService,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil
}
