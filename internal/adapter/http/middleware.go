package http

import (
    "strings"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/maab88/go-job-tracker-api/internal/platform"
)

func Authz(accessSecret []byte) gin.HandlerFunc {
    return func(c *gin.Context) {
        h := c.GetHeader("Authorization")
        if !strings.HasPrefix(h, "Bearer ") {
            c.AbortWithStatus(http.StatusUnauthorized); return
        }
        token := strings.TrimPrefix(h, "Bearer ")
        claims, err := platform.ParseValidate(token, accessSecret)
        if err != nil {
            c.AbortWithStatus(http.StatusUnauthorized); return
        }
        c.Set("userID", claims.UserID)
        c.Next()
    }
}
