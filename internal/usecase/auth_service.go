package usecase

import (
    "context"
    "errors"
    "time"
    "golang.org/x/crypto/bcrypt"
    "github.com/maab88/go-job-tracker-api/internal/domain"
    "github.com/maab88/go-job-tracker-api/internal/adapter/db"
    "github.com/maab88/go-job-tracker-api/internal/platform"
)

type AuthService struct {
    users *db.UserRepo
    accessSecret  []byte
    refreshSecret []byte
    accessTTL     time.Duration
    refreshTTL    time.Duration
}

func NewAuthService(users *db.UserRepo, cfg platform.Config) *AuthService {
    return &AuthService{
        users: users,
        accessSecret:  cfg.AccessSecret,
        refreshSecret: cfg.RefreshSecret,
        accessTTL:     cfg.AccessTTL,
        refreshTTL:    cfg.RefreshTTL,
    }
}

type TokenPair struct {
    AccessToken  string `json:"accessToken"`
    RefreshToken string `json:"refreshToken"`
}

func (s *AuthService) Register(ctx context.Context, email, password string) (domain.User, TokenPair, error) {
    u, err := s.users.CreateUser(ctx, email, password)
    if err != nil { return domain.User{}, TokenPair{}, err }
    return s.issueTokens(ctx, u.ID)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (domain.User, TokenPair, error) {
    u, err := s.users.GetByEmail(ctx, email)
    if err != nil { return domain.User{}, TokenPair{}, err }
    if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
        return domain.User{}, TokenPair{}, errors.New("invalid credentials")
    }
    return s.issueTokens(ctx, u.ID)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
    claims, err := platform.ParseValidate(refreshToken, s.refreshSecret)
    if err != nil { return TokenPair{}, errors.New("invalid refresh token") }
    active, err := s.users.IsRefreshTokenActive(ctx, claims.UserID, refreshToken)
    if err != nil || !active { return TokenPair{}, errors.New("refresh token not active") }
    // rotate: revoke old, issue new
    if err := s.users.RevokeRefreshToken(ctx, refreshToken); err != nil { return TokenPair{}, err }
    _, pair, err := s.issueTokens(ctx, claims.UserID)
    return pair, err
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
    return s.users.RevokeRefreshToken(ctx, refreshToken)
}

func (s *AuthService) issueTokens(ctx context.Context, userID int64) (domain.User, TokenPair, error) {
    acc, err := platform.SignAccessToken(userID, s.accessSecret, s.accessTTL)
    if err != nil { return domain.User{}, TokenPair{}, err }
    ref, err := platform.SignRefreshToken(userID, s.refreshSecret, s.refreshTTL)
    if err != nil { return domain.User{}, TokenPair{}, err }
    if err := s.users.StoreRefreshToken(ctx, userID, ref, time.Now().Add(s.refreshTTL)); err != nil {
        return domain.User{}, TokenPair{}, err
    }
    // fetch user for profile basics
    u := domain.User{ID: userID}
    return u, TokenPair{AccessToken: acc, RefreshToken: ref}, nil
}
