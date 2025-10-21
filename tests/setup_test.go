package tests

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/HatefBarari/todo-api/config"
	"github.com/HatefBarari/todo-api/internal/pkg/logger"
	pkgmongo "github.com/HatefBarari/todo-api/internal/pkg/mongo" // ← alias
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/bson"
	drivermongo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

var (
	testCfg *config.Config
	testLog *zap.Logger
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "mongo:7",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForListeningPort("27017/tcp"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("could not start mongo: %v", err)
	}
	defer container.Terminate(ctx)

	endpoint, err := container.Endpoint(ctx, "")
	if err != nil {
		log.Fatalf("endpoint: %v", err)
	}

	testCfg = &config.Config{
		Server: config.Server{Port: 8080, Mode: "test"},
		Mongo:  config.Mongo{URI: "mongodb://" + endpoint, DBName: "testdb"},
		Log:    config.Log{Level: "debug"},
		Auth: config.Auth{
			AccessSecret:   "test-access",
			RefreshSecret:  "test-refresh",
			AccessTTLMin:   15,
			RefreshTTLHour: 168,
		},
	}

	testLog, _ = logger.NewFile(testCfg.Log.Level, "logs/test.log")
	if err := pkgmongo.Connect(testCfg, testLog); err != nil {
		log.Fatalf("mongo connect: %v", err)
	}

	// Create unique index on email field for users collection
	idx := pkgmongo.UsersColl().Indexes()
	_, err = idx.CreateOne(ctx, drivermongo.IndexModel{
		Keys: bson.M{"email": 1}, 
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Printf("Warning: could not create email index: %v", err)
	}

	code := m.Run()
	os.Exit(code)
}