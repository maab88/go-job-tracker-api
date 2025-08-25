package db

import (
    "context"
    "time"
    "errors"
    "crypto/sha256"
    "encoding/hex"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"
    "github.com/maab88/go-job-tracker-api/internal/domain"
)

type UserRepo struct {
    pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

func (r *UserRepo) CreateUser(ctx context.Context, email, password string) (domain.User, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil { return domain.User{}, err }
    var u domain.User
    err = r.pool.QueryRow(ctx, `
        INSERT INTO users (email, password_hash) 
        VALUES ($1, $2) 
        RETURNING id, email, password_hash, created_at`,
        email, string(hash),
    ).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
    if err != nil { return domain.User{}, err }
    return u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (domain.User, error) {
    var u domain.User
    err := r.pool.QueryRow(ctx, `SELECT id, email, password_hash, created_at FROM users WHERE email=$1`, email).
        Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) { return domain.User{}, ErrNotFound }
        return domain.User{}, err
    }
    return u, nil
}

var ErrNotFound = errors.New("not found")

// Refresh tokens
func HashRefreshToken(token string) string {
    h := sha256.Sum256([]byte(token))
    return hex.EncodeToString(h[:])
}

func (r *UserRepo) StoreRefreshToken(ctx context.Context, userID int64, token string, expires time.Time) error {
    tokenHash := HashRefreshToken(token)
    _, err := r.pool.Exec(ctx, `
        INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)
    `, userID, tokenHash, expires)
    return err
}

func (r *UserRepo) RevokeRefreshToken(ctx context.Context, token string) error {
    tokenHash := HashRefreshToken(token)
    _, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1`, tokenHash)
    return err
}

func (r *UserRepo) IsRefreshTokenActive(ctx context.Context, userID int64, token string) (bool, error) {
    tokenHash := HashRefreshToken(token)
    var count int
    err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM refresh_tokens 
        WHERE user_id=$1 AND token_hash=$2 AND revoked_at IS NULL AND expires_at > now()
    `, userID, tokenHash).Scan(&count)
    return count == 1, err
}
