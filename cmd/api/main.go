package main

import (
	"context"
	"strconv"

	"github.com/HatefBarari/todo-api/config"
	"github.com/HatefBarari/todo-api/internal/pkg/auth"
	"github.com/HatefBarari/todo-api/internal/pkg/logger"
	pkgmongo "github.com/HatefBarari/todo-api/internal/pkg/mongo" // ← alias
	"github.com/HatefBarari/todo-api/internal/todo"
	"github.com/HatefBarari/todo-api/internal/user"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson"
	drivermongo "go.mongodb.org/mongo-driver/mongo" // ← اگر جایی لازم شد
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load("./config/config.local.yaml")
	if err != nil {
		panic(err)
	}
	// log, err := logger.New(cfg.Log.Level)
	log, err := logger.NewFile(cfg.Log.Level, "logs/app.log")
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	e := echo.New()
	// user handler
	userHandler := user.NewHandler(cfg)
	// todo handler
	todoHandler := todo.NewHandler(cfg)
	// JWT Middleware
	jwtMiddleware := auth.Middleware(cfg)
	//start routes
	// Public
	e.POST("/register", userHandler.Register)
	e.POST("/login", userHandler.Login)
	e.POST("/auth/refresh", userHandler.Refresh)

	// Protected
	todoGroup := e.Group("/todos", jwtMiddleware)
	{
		todoGroup.GET("", todoHandler.List)
		todoGroup.POST("", todoHandler.Create)
		todoGroup.GET("/:id", todoHandler.Get)
		todoGroup.PUT("/:id", todoHandler.Update)
		todoGroup.DELETE("/:id", todoHandler.Delete)
	}

	//end routes
	if err := pkgmongo.Connect(cfg, log); err != nil {
		log.Fatal("mongo connect", zap.Error(err))
	}
	idx := pkgmongo.UsersColl().Indexes()
	_, _ = idx.CreateOne(context.Background(), drivermongo.IndexModel{ // ← از اسم alias استفاده کن
		Keys: bson.M{"email": 1}, Options: options.Index().SetUnique(true),
	})
	
	// log info
	log.Info("starting server", zap.Int("port", cfg.Server.Port))
	e.Logger.Fatal(e.Start(":" + strconv.Itoa(cfg.Server.Port)))

}

