package router

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"starter/common/result"
	"starter/config"
	"starter/controller"
	"starter/middleware"
	"starter/repository"
	"starter/service"
)

func New(ctx context.Context, db *gorm.DB, key string, secure bool, cfg config.Files) (http.Handler, error) {
	access, err := service.NewAccessService(repository.SystemRepository{DB: db})
	if err != nil {
		return nil, err
	}
	engine := gin.New()
	handler := middleware.Requests(engine)
	engine.NoRoute(func(c *gin.Context) { result.Fail(c, 404, "ROUTE_NOT_FOUND", "接口不存在") })
	engine.SetTrustedProxies(nil)
	engine.GET("/health/live", func(c *gin.Context) { c.Status(200) })
	engine.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()
		if db.WithContext(ctx).Exec("SELECT 1 FROM sys_user LIMIT 1").Error != nil {
			result.Fail(c, 503, "SERVICE_UNAVAILABLE", "服务暂不可用")
			return
		}
		c.Status(200)
	})
	api := engine.Group("/api/v1")
	auth := service.NewAuthService(repository.AuthRepository{DB: db}, key, time.Now)
	a := controller.NewAuthController(auth, secure)
	a.Register(api)
	var storage service.FileStorage = repository.LocalFiles{Directory: cfg.Directory}
	if cfg.Driver == "s3" {
		storage = repository.NewS3Files(cfg)
	}
	files := service.FileService{Access: access, Storage: storage, MaxBytes: cfg.MaxBytes}
	go files.Cleanup(ctx)
	go service.RunTasks(ctx, repository.SystemRepository{DB: db})
	controller.Register(api.Group("", middleware.Require(auth), controller.WithFiles(files)), access, a)
	return handler, nil
}
