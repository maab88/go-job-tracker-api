package platform

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID int64 `json:"uid"`
    jwt.RegisteredClaims
}

func SignAccessToken(userID int64, secret []byte, ttl time.Duration) (string, error) {
    c := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
    return token.SignedString(secret)
}

func SignRefreshToken(userID int64, secret []byte, ttl time.Duration) (string, error) {
    c := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
    return token.SignedString(secret)
}

func ParseValidate(tokenStr string, secret []byte) (*Claims, error) {
    var claims Claims
    tkn, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (interface{}, error) {
        return secret, nil
    })
    if err != nil {
        return nil, err
    }
    if !tkn.Valid {
        return nil, jwt.ErrTokenMalformed
    }
    return &claims, nil
}
