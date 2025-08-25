package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/maab88/go-job-tracker-api/internal/usecase"
    "github.com/maab88/go-job-tracker-api/internal/adapter/db"
    "github.com/maab88/go-job-tracker-api/internal/platform"
)

type registerReq struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
}
type loginReq registerReq

func NewRouter(cfg platform.Config, logger *platform.Logger, pool *pgxpool.Pool) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery())
    r.Use(gin.Logger())

    // health
    r.GET("/v1/health", func(c *gin.Context){ c.JSON(http.StatusOK, gin.H{"status":"ok"}) })

    // deps
    userRepo := db.NewUserRepo(pool)
    auth := usecase.NewAuthService(userRepo, cfg)

    api := r.Group("/v1")
    {
        api.POST("/auth/register", func(c *gin.Context){
            var req registerReq
            if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
            }
            u, tokens, err := auth.Register(c, req.Email, req.Password)
            if err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
            }
            c.JSON(http.StatusCreated, gin.H{"user": gin.H{"id": u.ID, "email": req.Email}, "tokens": tokens})
        })

        api.POST("/auth/login", func(c *gin.Context){
            var req loginReq
            if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
            }
            u, tokens, err := auth.Login(c, req.Email, req.Password)
            if err != nil {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"}); return
            }
            c.JSON(http.StatusOK, gin.H{"user": gin.H{"id": u.ID, "email": req.Email}, "tokens": tokens})
        })

        api.POST("/auth/refresh", func(c *gin.Context){
            var body struct{ RefreshToken string `json:"refreshToken"` }
            if err := c.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
                c.JSON(http.StatusBadRequest, gin.H{"error":"refreshToken required"}); return
            }
            pair, err := auth.Refresh(c, body.RefreshToken)
            if err != nil {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh"}); return
            }
            c.JSON(http.StatusOK, gin.H{"tokens": pair})
        })

        api.POST("/auth/logout", func(c *gin.Context){
            var body struct{ RefreshToken string `json:"refreshToken"` }
            if err := c.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
                c.JSON(http.StatusBadRequest, gin.H{"error":"refreshToken required"}); return
            }
            if err := auth.Logout(c, body.RefreshToken); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
            }
            c.Status(http.StatusNoContent)
        })

        // Protected routes demo
        protected := api.Group("")
        protected.Use(Authz(cfg.AccessSecret))
        protected.GET("/me", func(c *gin.Context){
            uid, _ := c.Get("userID")
            c.JSON(http.StatusOK, gin.H{"id": uid})
        })
    }

    return r
}
