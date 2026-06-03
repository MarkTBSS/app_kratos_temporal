package server

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "policy-service/api/policy/v1"
	"policy-service/internal/conf"
	"policy-service/internal/service"
)

func NewHTTPServer(c *conf.Config, svc *service.PolicyService) *http.Server {
	srv := http.NewServer(
		http.Address(c.Server.HTTP.Addr),
	)
	v1.RegisterPolicyHTTPServer(srv, svc)
	return srv
}
