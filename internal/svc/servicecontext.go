// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"log"

	"github.com/gpencil/short_url/internal/config"
	"github.com/gpencil/short_url/internal/service"
	"github.com/gpencil/short_url/internal/storage"
)

type ServiceContext struct {
	Config          config.Config
	ShortURLService *service.ShortURLService
}

func NewServiceContext(c config.Config) *ServiceContext {
	var stor service.Storage

	mysqlStorage, err := storage.NewMySQLStorage(storage.MySQLConfig{
		Host:     c.MySQL.Host,
		Port:     c.MySQL.Port,
		User:     c.MySQL.User,
		Password: c.MySQL.Password,
		Database: c.MySQL.Database,
	})
	if err != nil {
		log.Fatalf("Failed to initialize MySQL storage: %v", err)
	}
	stor = mysqlStorage

	// 初始化短链接服务
	shortURLService := service.NewShortURLService(stor, c.ShortURL.Length)

	return &ServiceContext{
		Config:          c,
		ShortURLService: shortURLService,
	}
}
