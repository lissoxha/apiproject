package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lissoxha/apiproject/internal/config"
	"github.com/lissoxha/apiproject/internal/handler"
	"github.com/lissoxha/apiproject/internal/middleware"
	"github.com/lissoxha/apiproject/internal/model"
	"github.com/lissoxha/apiproject/internal/repository"
	"github.com/lissoxha/apiproject/internal/service"
	_ "github.com/lissoxha/apiproject/pkg/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Task Manager API
// @version 1.0
// @description REST API for managing tasks
// @BasePath /
func main() {
	cfg := config.Load()

	db, err := repository.NewDB(cfg.DatabaseURL)
	config.Must(err)
	config.Must(db.AutoMigrate(&model.User{}, &model.Task{}))

	usersRepo := repository.NewUserRepository(db)
	tasksRepo := repository.NewTaskRepository(db)

	authSvc := service.NewAuthService(usersRepo)
	taskSvc := service.NewTaskService(tasksRepo)

	authH := handler.NewAuthHandler(cfg, authSvc)
	taskH := handler.NewTaskHandler(taskSvc)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/users/register", authH.Register)
	r.POST("/users/login", authH.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		auth.POST("/tasks", taskH.Create)
		auth.GET("/tasks", taskH.List)
		auth.GET("/tasks/:id", taskH.Get)
		auth.PUT("/tasks/:id", taskH.Update)
		auth.DELETE("/tasks/:id", taskH.Delete)
	}

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)

	sqlDB, _ := db.DB()
	defer sqlDB.Close()
}
