package server

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "user-service/api/user/v1"
	"user-service/internal/conf"
	"user-service/internal/service"
)

func NewHTTPServer(c *conf.Config, svc *service.UserService) *http.Server {
	srv := http.NewServer(
		http.Address(c.Server.HTTP.Addr),
	)
	v1.RegisterUserHTTPServer(srv, svc)
	return srv
}
