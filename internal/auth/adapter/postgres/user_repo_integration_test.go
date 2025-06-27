package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/gorm"

	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/common/database"
)

var (
	testDB *gorm.DB
)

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
	database.RegisterModels(&domain.User{})
	if err := database.RunMigrations(testDB, &domain.User{}); err != nil {
		fmt.Println("migrate", err)
		_ = c.Terminate(ctx)
		os.Exit(1)
	}

	code := m.Run()

	_ = c.Terminate(ctx)
	os.Exit(code)
}

func seed(t *testing.T) {
	s := time.Now().UnixNano()
	if err := gofakeit.Seed(s); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", s)
}

func TestUserRepoCRUD(t *testing.T) {
	seed(t)
	ctx := context.Background()
	repo := NewAuthRepo(testDB)

	u := &domain.User{
		Email:    gofakeit.Email(),
		Username: gofakeit.Username(),
		Password: "Password1!",
	}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Fatal("expected id set")
	}

	byEmail, err := repo.FindByEmail(ctx, u.Email)
	if err != nil || byEmail.ID != u.ID {
		t.Fatalf("find by email: %v", err)
	}

	byID, err := repo.FindByID(ctx, u.ID)
	if err != nil || byID.Email != u.Email {
		t.Fatalf("find by id: %v", err)
	}

	byUser, err := repo.FindByUsername(ctx, u.Username)
	if err != nil || byUser.ID != u.ID {
		t.Fatalf("find by username: %v", err)
	}

	u.Email = gofakeit.Email()
	u.Username = gofakeit.Username()
	u.Password = "NewPassword1!"
	u.EmailVerified = true
	u.UpdatedAt = time.Now()
	if err := repo.Update(ctx, u); err != nil {
		t.Fatalf("update: %v", err)
	}
	upd, err := repo.FindByID(ctx, u.ID)
	if err != nil || upd.Email != u.Email || upd.Username != u.Username || !upd.EmailVerified {
		t.Fatalf("verify update: %v", err)
	}

	if err := repo.Delete(ctx, u); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.FindByID(ctx, u.ID); err == nil {
		t.Fatal("expected not found")
	}
}
