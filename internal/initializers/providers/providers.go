package providers

import (
	"github.com/xelilovkamran/golang-restapi-template/internal/domain/user"
	"github.com/xelilovkamran/golang-restapi-template/internal/infrastructure/persistence/postgres"
	"github.com/xelilovkamran/golang-restapi-template/internal/interfaces/http/handler"
	"go.uber.org/fx"
)

func Dependencies() []interface{} {
	return []interface{}{
		NewConfig,
		NewLogger,
		NewRouter,
		NewServer,
		postgres.NewDatabase,

		fx.Annotate(
			postgres.NewUserRepository,
			fx.As(new(user.Repository)),
		),
		fx.Annotate(
			user.NewService,
			fx.As(new(handler.UserService)),
		),

		handler.NewUserHandler,
	}
}
