package main

import (
	"flag"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/transport/http"
	"go.temporal.io/sdk/client"

	"user-service/internal/conf"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "conf", "./configs", "config path")
}

func newApp(httpSrv *http.Server) *kratos.App {
	return kratos.New(
		kratos.Server(httpSrv),
	)
}

func main() {
	flag.Parse()

	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// สร้าง Temporal client
	temporalClient, err := client.Dial(client.Options{})
	if err != nil {
		panic("failed to connect Temporal: " + err.Error())
	}
	defer temporalClient.Close()

	// Wire สร้าง app ให้ (ส่ง temporalClient เข้าไปด้วย)
	app, err := initApp(&bc, temporalClient)
	if err != nil {
		panic(err)
	}

	if err := app.Run(); err != nil {
		panic(err)
	}
}
