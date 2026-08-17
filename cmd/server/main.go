package main

import (
	"context"
	"log"

	"github.com/xelilovkamran/golang-restapi-template/internal/initializers/invokers"
	"github.com/xelilovkamran/golang-restapi-template/internal/initializers/providers"
	"go.uber.org/fx"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	app := fx.New(
		fx.Provide(providers.Dependencies()...),
		fx.Invoke(invokers.Invokers()...),
	)

	if err := app.Start(ctx); err != nil {
		log.Fatalln("Error starting app: ", err)
	}

	<-app.Done()

	defer cancel()
	_ = app.Stop(ctx)
}
