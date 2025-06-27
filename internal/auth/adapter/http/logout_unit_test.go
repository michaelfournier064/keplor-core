package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authapp "github.com/KeplorStudios/keplor-core/internal/auth/app"
	authdomain "github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/common/service"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/google/uuid"
)

type stubRepo struct{}

func (stubRepo) Create(context.Context, *authdomain.User) error                   { return nil }
func (stubRepo) FindByEmail(context.Context, string) (*authdomain.User, error)    { return nil, nil }
func (stubRepo) FindByID(context.Context, uuid.UUID) (*authdomain.User, error)    { return nil, nil }
func (stubRepo) Update(context.Context, *authdomain.User) error                   { return nil }
func (stubRepo) Delete(context.Context, *authdomain.User) error                   { return nil }
func (stubRepo) FindByUsername(context.Context, string) (*authdomain.User, error) { return nil, nil }

type stubTokenService struct{ deleted string }

func (s *stubTokenService) GenerateToken(context.Context, string, string, time.Duration) (string, error) {
	return "", nil
}
func (s *stubTokenService) ValidateToken(context.Context, string, string) (*tokenport.Token, error) {
	return &tokenport.Token{}, nil
}
func (s *stubTokenService) DeleteToken(ctx context.Context, tok string) error {
	s.deleted = tok
	return nil
}
func (s *stubTokenService) DeleteAllTokens(context.Context, string) error { return nil }

func TestLogoutHandler(t *testing.T) {
	tokenSvc := &stubTokenService{}
	svc := authapp.NewService(stubRepo{}, &service.Service{TokenService: tokenSvc})
	h := NewHTTPHandlerWithJWT(svc, &logger.StdLogger{}, "secret")

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	sessTok := uuid.NewString()
	ctx := context.WithValue(req.Context(), utils.MiddlewareSessionKey(), sessTok)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	h.Logout(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%d", w.Code)
	}
	if tokenSvc.deleted != sessTok {
		t.Fatalf("not deleted")
	}
}
