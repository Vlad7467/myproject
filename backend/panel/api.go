package panel

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/dgrijalva/jwt-go"
    "time"
)

type Config struct {
    PanelPort int    `yaml:"panel_port"`
    JWTSecret string `yaml:"jwt_secret"`
    // ... other fields
}

func LoadConfig(path string) *Config {
    // read YAML, return config
    return &Config{PanelPort: 8080, JWTSecret: "default"}
}

func SetupRouter(cfg *Config, vpnMgr interface{}, proxySrv interface{}) *gin.Engine {
    r := gin.Default()

    // Middleware
    r.Use(gin.Logger())
    r.Use(gin.Recovery())

    // Public endpoints
    r.POST("/api/login", func(c *gin.Context) {
        wallet := c.PostForm("wallet")
        license, err := VerifyLicense(wallet)
        if err != nil {
            c.JSON(401, gin.H{"error": "invalid license"})
            return
        }
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
            "sub": wallet,
            "exp": license.Expires.Unix(),
        })
        tokenString, _ := token.SignedString([]byte(cfg.JWTSecret))
        c.JSON(200, gin.H{"token": tokenString, "max_users": license.MaxUsers})
    })

    auth := r.Group("/api", AuthMiddleware(cfg.JWTSecret))
    {
        // VPN endpoints
        auth.POST("/vpn/user", func(c *gin.Context) {
            // create new VPN user
            c.JSON(200, gin.H{"config": "wireguard config"})
        })
        // Proxy endpoints
        auth.POST("/proxy/onion", func(c *gin.Context) {
            // deploy new .onion
            c.JSON(200, gin.H{"onion": "abcdef.onion"})
        })
        // Marketing endpoints
        auth.POST("/marketing/onion/gen", func(c *gin.Context) {
            c.JSON(200, gin.H{"links": []string{"a.onion", "b.onion"}})
        })
        auth.POST("/marketing/forum/post", func(c *gin.Context) {
            // start bot
            c.JSON(200, gin.H{"status": "posted"})
        })
    }

    // Serve static frontend
    r.Static("/", "./static")
    return r
}

func AuthMiddleware(secret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
            return
        }
        // validate JWT
        _, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
            return []byte(secret), nil
        })
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
            return
        }
        c.Next()
    }
}
