package providers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xelilovkamran/golang-restapi-template/internal/config"
	"go.uber.org/zap"
)

func NewServer(cfg *config.Config, router *gin.Engine, logger *zap.Logger) *http.Server {
	logger.Info("Starting server on Port " + strconv.Itoa(cfg.Port))

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

}
