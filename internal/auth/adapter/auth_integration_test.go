package adapter

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/auth/adapter/postgres"
	authapp "github.com/KeplorStudios/keplor-core/internal/auth/app"
	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	authport "github.com/KeplorStudios/keplor-core/internal/auth/port"
	"github.com/KeplorStudios/keplor-core/internal/common/database"
	"github.com/KeplorStudios/keplor-core/internal/common/email"
	"github.com/KeplorStudios/keplor-core/internal/common/service"
	tokenpg "github.com/KeplorStudios/keplor-core/internal/token/adapter/postgres"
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
	database.RegisterModels(&domain.User{}, &tokenport.Token{})
	if err := database.RunMigrations(testDB); err != nil {
		fmt.Println("migrate", err)
		_ = c.Terminate(ctx)
		os.Exit(1)
	}

	code := m.Run()

	_ = c.Terminate(ctx)
	os.Exit(code)
}

func startSMTPServer(t *testing.T) (string, func()) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				if _, err := conn.Write([]byte("220 local\r\n")); err != nil {
					return
				}
				buf := make([]byte, 512)
				for {
					n, err := conn.Read(buf)
					if err != nil {
						return
					}
					line := string(buf[:n])
					if len(line) >= 4 && line[:4] == "EHLO" {
						if _, err := conn.Write([]byte("250 local\r\n")); err != nil {
							return
						}
					} else if len(line) >= 4 && line[:4] == "MAIL" {
						if _, err := conn.Write([]byte("250 ok\r\n")); err != nil {
							return
						}
					} else if len(line) >= 4 && line[:4] == "RCPT" {
						if _, err := conn.Write([]byte("250 ok\r\n")); err != nil {
							return
						}
					} else if len(line) >= 4 && line[:4] == "DATA" {
						if _, err := conn.Write([]byte("354 go\r\n")); err != nil {
							return
						}
					} else if line == ".\r\n" {
						if _, err := conn.Write([]byte("250 ok\r\n")); err != nil {
							return
						}
					} else if len(line) >= 4 && line[:4] == "QUIT" {
						if _, err := conn.Write([]byte("221 bye\r\n")); err != nil {
							return
						}
						return
					} else {
						if _, err := conn.Write([]byte("250 ok\r\n")); err != nil {
							return
						}
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String(), func() { ln.Close() }
}

func TestAuthWorkflow(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	ctx := context.Background()
	db := testDB

	taddr, stop := startSMTPServer(t)
	defer stop()
	hostS, portS, _ := net.SplitHostPort(taddr)
	sender := &email.SMTPSender{Host: hostS, Port: portS, From: "from@test", Env: "dev"}

	tokenRepo := tokenpg.NewGormRepository(db)
	tokenSvc := tokenapp.NewService(tokenRepo)
	psvc := service.NewService(sender, tokenSvc)
	userRepo := postgres.NewAuthRepo(db)
	svc := authapp.NewService(userRepo, psvc)

	req := &authport.RegisterRequest{Email: gofakeit.Email(), Username: gofakeit.Username(), Password: "Password1!"}
	user, err := svc.Register(ctx, req)
	if err != nil {
		t.Fatal(err)
	}

	token, err := tokenSvc.GenerateToken(ctx, user.ID.String(), "email_verification", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.VerifyEmail(ctx, &authport.VerifyEmailRequest{Token: token})
	if err != nil {
		t.Fatal(err)
	}

	if _, err = svc.Authenticate(ctx, req.Email, req.Password); err != nil {
		t.Fatal(err)
	}
	sess, err := tokenSvc.GenerateToken(ctx, user.ID.String(), "session", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tokenSvc.ValidateToken(ctx, sess, "session"); err != nil {
		t.Fatal(err)
	}
	if err := tokenSvc.DeleteToken(ctx, sess); err != nil {
		t.Fatal(err)
	}
	if _, err := tokenSvc.ValidateToken(ctx, sess, "session"); err == nil {
		t.Fatal("expected invalid token after delete")
	}

	if err := svc.DeleteAccount(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
}
