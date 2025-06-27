package app

import (
	"context"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"

	authdomain "github.com/KeplorStudios/keplor-core/internal/auth/domain"
	authport "github.com/KeplorStudios/keplor-core/internal/auth/port"
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/service"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
)

// seed seeds gofakeit and logs the seed for reproducibility.
func seed(t *testing.T) {
	s := time.Now().UnixNano()
	if err := gofakeit.Seed(s); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", s)
}

// fakeEmailService records the last email sent.
type fakeEmailService struct {
	to      string
	subject string
	body    string
}

func (f *fakeEmailService) SendEmail(to, subject, body string) error {
	f.to = to
	f.subject = subject
	f.body = body
	return nil
}

// fakeTokenService stores tokens in memory for tests.
type fakeTokenService struct {
	tokens        map[string]tokenport.Token
	lastGenerated string
}

func newFakeTokenService() *fakeTokenService {
	return &fakeTokenService{tokens: make(map[string]tokenport.Token)}
}

func (f *fakeTokenService) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	tok := uuid.NewString()
	f.tokens[tok] = tokenport.Token{Token: tok, UserID: userID, Type: tokenType, ExpiresAt: time.Now().Add(expiresIn).UnixMilli()}
	f.lastGenerated = tok
	return tok, nil
}

func (f *fakeTokenService) ValidateToken(ctx context.Context, token, tokenType string) (*tokenport.Token, error) {
	t, ok := f.tokens[token]
	if !ok || t.Type != tokenType || time.Now().After(time.UnixMilli(t.ExpiresAt)) {
		return nil, errors.ErrInvalidOrExpiredToken
	}
	return &t, nil
}

func (f *fakeTokenService) DeleteToken(ctx context.Context, token string) error {
	delete(f.tokens, token)
	return nil
}

func (f *fakeTokenService) DeleteAllTokens(ctx context.Context, userID string) error {
	for k, v := range f.tokens {
		if v.UserID == userID {
			delete(f.tokens, k)
		}
	}
	return nil
}

// fakeUserRepo is an in-memory implementation of UserRepository.
type fakeUserRepo struct {
	users map[uuid.UUID]*authdomain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[uuid.UUID]*authdomain.User)}
}

func (r *fakeUserRepo) Create(ctx context.Context, u *authdomain.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	r.users[u.ID] = u
	return nil
}

func (r *fakeUserRepo) FindByEmail(ctx context.Context, email string) (*authdomain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (r *fakeUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*authdomain.User, error) {
	if u, ok := r.users[id]; ok {
		return u, nil
	}
	return nil, nil
}

func (r *fakeUserRepo) Update(ctx context.Context, u *authdomain.User) error {
	if _, ok := r.users[u.ID]; ok {
		r.users[u.ID] = u
	}
	return nil
}

func (r *fakeUserRepo) Delete(ctx context.Context, u *authdomain.User) error {
	delete(r.users, u.ID)
	return nil
}

func (r *fakeUserRepo) FindByUsername(ctx context.Context, username string) (*authdomain.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, nil
}

func newTestService() (*Service, *fakeUserRepo, *fakeTokenService, *fakeEmailService) {
	repo := newFakeUserRepo()
	tokenSvc := newFakeTokenService()
	emailSvc := &fakeEmailService{}
	psvc := service.NewService(emailSvc, tokenSvc)
	svc := NewService(repo, psvc)
	return svc, repo, tokenSvc, emailSvc
}

func TestService_RegisterAuthenticateVerify(t *testing.T) {
	seed(t)
	svc, repo, tokenSvc, emailSvc := newTestService()
	ctx := context.Background()

	req := &authport.RegisterRequest{
		Email:    gofakeit.Email(),
		Username: gofakeit.Username(),
		Password: "Password1!",
	}

	user, err := svc.Register(ctx, req)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.Email != req.Email || user.Username != req.Username {
		t.Fatalf("user mismatch")
	}
	if emailSvc.to != req.Email || tokenSvc.lastGenerated == "" {
		t.Fatalf("email or token not generated")
	}
	// auth should fail before email verification
	if _, err := svc.Authenticate(ctx, req.Email, req.Password); err == nil {
		t.Fatal("expected auth failure before verify")
	}

	if _, err := svc.VerifyEmail(ctx, &authport.VerifyEmailRequest{Token: tokenSvc.lastGenerated}); err != nil {
		t.Fatalf("verify email: %v", err)
	}

	authUser, err := svc.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	if authUser.ID != user.ID {
		t.Fatalf("auth user id mismatch")
	}
	if _, ok := repo.users[user.ID]; !ok {
		t.Fatalf("user not stored")
	}
}

func TestService_ResetPasswordAndUpdateUser(t *testing.T) {
	seed(t)
	svc, _, tokenSvc, _ := newTestService()
	ctx := context.Background()

	req := &authport.RegisterRequest{Email: gofakeit.Email(), Username: gofakeit.Username(), Password: "Password1!"}
	user, err := svc.Register(ctx, req)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := svc.VerifyEmail(ctx, &authport.VerifyEmailRequest{Token: tokenSvc.lastGenerated}); err != nil {
		t.Fatalf("verify email: %v", err)
	}

	resetTok, _ := tokenSvc.GenerateToken(ctx, user.ID.String(), "password_reset", time.Hour)
	oldHash := user.Password
	if err := svc.ResetPassword(ctx, resetTok, "NewPassword1!"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if user.Password == oldHash || user.Password == "NewPassword1!" {
		t.Fatalf("password not changed")
	}

	newEmail := gofakeit.Email()
	newUsername := gofakeit.Username()
	updated, err := svc.UpdateUser(ctx, user.ID, &authport.UpdateUserRequest{Email: newEmail, Username: newUsername, Password: "AnotherPass1!"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Email != newEmail || updated.Username != newUsername {
		t.Fatalf("update failed")
	}
	if updated.Password == "AnotherPass1!" {
		t.Fatalf("password not hashed")
	}
}

func TestService_GenerateSessionAndDeleteAccount(t *testing.T) {
	seed(t)
	svc, repo, tokenSvc, _ := newTestService()
	ctx := context.Background()

	req := &authport.RegisterRequest{Email: gofakeit.Email(), Username: gofakeit.Username(), Password: "Password1!"}
	user, err := svc.Register(ctx, req)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := svc.VerifyEmail(ctx, &authport.VerifyEmailRequest{Token: tokenSvc.lastGenerated}); err != nil {
		t.Fatalf("verify email: %v", err)
	}

	sess, err := svc.GenerateSessionToken(ctx, user.ID.String(), time.Hour)
	if err != nil || sess == "" {
		t.Fatalf("session token err: %v", err)
	}
	if _, ok := tokenSvc.tokens[sess]; !ok {
		t.Fatalf("token not stored")
	}

	// add another token and then delete account
	if _, err := tokenSvc.GenerateToken(ctx, user.ID.String(), "other", time.Hour); err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if err := svc.DeleteAccount(ctx, user.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	if _, ok := repo.users[user.ID]; ok {
		t.Fatalf("user not deleted")
	}
	for _, tkn := range tokenSvc.tokens {
		if tkn.UserID == user.ID.String() {
			t.Fatalf("tokens not deleted")
		}
	}
}
