package adapter

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/database"
	"github.com/KeplorStudios/keplor-core/internal/token/adapter/postgres"
	tokenapp "github.com/KeplorStudios/keplor-core/internal/token/app"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "postgres",
			"POSTGRES_PASSWORD": "postgres",
			"POSTGRES_DB":       "keplor_core_test",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp"),
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	if err != nil {
		fmt.Println("container start", err)
		os.Exit(1)
	}
	host, _ := c.Host(ctx)
	port, _ := c.MappedPort(ctx, "5432")
	dsn := fmt.Sprintf("postgres://postgres:postgres@%s:%s/keplor_core_test?sslmode=disable", host, port.Port())
	os.Setenv("DATABASE_URL", dsn)
	if testDB, err = database.InitDB(); err != nil {
		fmt.Println("db init", err)
		_ = c.Terminate(ctx)
		os.Exit(1)
	}
	if err := testDB.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		fmt.Println("extension", err)
		_ = c.Terminate(ctx)
		os.Exit(1)
	}
	// Register models for migration
	database.RegisterModels(&tokenport.Token{})
	if err := database.RunMigrations(testDB); err != nil {
		fmt.Println("migrate", err)
		_ = c.Terminate(ctx)
		os.Exit(1)
	}

	code := m.Run()

	_ = c.Terminate(ctx)
	os.Exit(code)
}

func TestTokenServiceIntegration(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	ctx := context.Background()
	db := testDB
	repo := postgres.NewGormRepository(db)
	svc := tokenapp.NewService(repo)
	uid := gofakeit.UUID()
	plain, err := svc.GenerateToken(ctx, uid, "reset", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateToken(ctx, plain, "reset"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteToken(ctx, plain); err != nil {
		t.Fatal(err)
	}
	_ = svc.DeleteAllTokens(ctx, uid)
}
