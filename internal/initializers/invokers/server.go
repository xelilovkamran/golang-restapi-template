package invokers

import (
	"context"
	"net/http"
	"runtime"

	"github.com/xelilovkamran/golang-restapi-template/internal/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func StartServer(lc fx.Lifecycle, cfg *config.Config, logger *zap.Logger, srv *http.Server) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting HTTP server",
				zap.String("service", cfg.ServiceName),
				zap.String("environment", cfg.Environment),
				zap.Int("port", cfg.Port),
				zap.Int("GOMAXPROCS", runtime.GOMAXPROCS(0)),
			)

			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Fatal("failed to start server", zap.Error(err))
					panic(err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}
