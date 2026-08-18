package postgres

import (
	"fmt"

	"github.com/xelilovkamran/golang-restapi-template/internal/config"
	"github.com/xelilovkamran/golang-restapi-template/internal/domain/user"
	"go.uber.org/zap"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabase(cfg *config.Config, logger *zap.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(gormpg.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	if err := db.AutoMigrate(&user.User{}); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	logger.Info("database connected", zap.String("host", cfg.DBHost))
	return db, nil
}
