package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWT için gizli anahtar - production'da mutlaka .env'den almalıyız
var jwtSecret = []byte(getEnv("JWT_SECRET", "your-secret-key-change-in-production"))

// User - kullanıcı bilgilerini tuttuğumuz struct
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// LoginRequest - kullanıcı giriş yaparken gönderdiği bilgiler
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// TokenResponse - login olunca kullanıcıya döndüğümüz JWT token
type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"`
}

// Claims - JWT token içinde sakladığımız kullanıcı bilgileri
type Claims struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken - kullanıcı için yeni bir JWT token oluşturuyoruz
func GenerateToken(user *User) (string, int64, error) {
	// Token 24 saat geçerli olacak
	expirationTime := time.Now().Add(24 * time.Hour)

	// Token içine kullanıcı bilgilerini koyuyoruz
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "api-gateway",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", 0, err
	}

	return tokenString, expirationTime.Unix(), nil
}

// ValidateToken - gelen JWT token'ı kontrol edip geçerliyse içindeki bilgileri döndürüyoruz
func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	// Token'ı parse edip doğruluyoruz
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}

// JWTAuthMiddleware - her istekte Authorization header'daki JWT token'ı kontrol eden middleware
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorization header var mı kontrol ediyoruz
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// "Bearer <token>" formatında mı diye kontrol ediyoruz
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		claims, err := ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Token geçerliyse, kullanıcı bilgilerini context'e kaydediyoruz ki sonraki handler'lar kullanabilsin
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RateLimiter - istek sınırlama için token bucket algoritması kullanıyoruz
// Her IP için ayrı token sayısı tutuyoruz
type RateLimiter struct {
	tokens     map[string]int // IP adreslerine göre kalan token sayıları
	maxTokens  int            // Her IP için maksimum token sayısı
	refillRate int            // Saniyede kaç token yenileneceği
	mu         sync.Mutex     // Aynı anda birden fazla goroutine erişmesin diye mutex
}

func NewRateLimiter(maxTokens, refillRate int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(map[string]int),
		maxTokens:  maxTokens,
		refillRate: refillRate,
	}

	// Arka planda sürekli çalışan bir goroutine ile token'ları yeniliyoruz
	go func() {
		ticker := time.NewTicker(time.Second)
		for range ticker.C {
			// Her saniye çalışıyor
			rl.mu.Lock()
			for ip := range rl.tokens {
				// Her IP için token sayısını artırıyoruz
				rl.tokens[ip] += refillRate
				// Ama maksimum değeri geçmesin diye kontrol ediyoruz
				if rl.tokens[ip] > maxTokens {
					rl.tokens[ip] = maxTokens
				}
			}
			rl.mu.Unlock()
		}
	}()

	return rl
}

func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Bu IP ilk defa istek atıyorsa, maksimum token ver
	if _, exists := rl.tokens[ip]; !exists {
		rl.tokens[ip] = rl.maxTokens
	}

	// Token varsa izin ver ve token sayısını azalt
	if rl.tokens[ip] > 0 {
		rl.tokens[ip]--
		return true
	}
	// Token kalmadıysa izin verme
	return false
}

// RateLimitMiddleware - rate limiting kontrolü yapan middleware
func RateLimitMiddleware(rl *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// İstemcinin IP adresini alıyoruz
		ip := c.ClientIP()
		// Bu IP için izin var mı kontrol ediyoruz
		if !rl.Allow(ip) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// ProxyMiddleware - istekleri başka bir servise yönlendiren reverse proxy
func ProxyMiddleware(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Hedef servisin URL'ini parse ediyoruz
		targetURL, err := url.Parse(target)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid target URL"})
			c.Abort()
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(targetURL)

		// İsteği hedef servise göndermeden önce düzenliyoruz
		proxy.Director = func(req *http.Request) {
			req.URL.Scheme = targetURL.Scheme
			req.URL.Host = targetURL.Host
			req.Host = targetURL.Host
			req.URL.Path = c.Request.URL.Path
			req.URL.RawQuery = c.Request.URL.RawQuery

			// JWT'den aldığımız kullanıcı bilgilerini header olarak ekliyoruz
			// Böylece diğer servisler de kim istek attığını bilsin
			if userId, exists := c.Get("userId"); exists {
				req.Header.Set("X-User-ID", userId.(string))
			}
			if username, exists := c.Get("username"); exists {
				req.Header.Set("X-Username", username.(string))
			}
			if role, exists := c.Get("role"); exists {
				req.Header.Set("X-User-Role", role.(string))
			}
		}

		// Proxy'de hata olursa ne yapacağımızı belirliyoruz
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("Proxy error: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Service unavailable"})
		}

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Ayarları environment variable'lardan okuyoruz
	port := getEnv("GATEWAY_PORT", ":8080")
	driverServiceURL := getEnv("DRIVER_SERVICE_URL", "http://localhost:8081")
	env := getEnv("ENV", "development")

	// JWT secret'ı environment'tan alıyoruz (varsa)
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		jwtSecret = []byte(secret)
	}

	// Production'daysa Gin'i release mode'a alıyoruz (daha performanslı)
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Gin router'ı oluşturuyoruz
	r := gin.Default()

	// Rate limiter'ı başlatıyoruz (100 token max, saniyede 10 yenileme)
	rateLimiter := NewRateLimiter(100, 10)

	// Tüm route'lara uygulanacak middleware'leri ekliyoruz
	r.Use(RateLimitMiddleware(rateLimiter))

	// Health check endpoint - servisin ayakta olup olmadığını kontrol için
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "api-gateway",
		})
	})

	// Authentication route'ları - herkese açık
	auth := r.Group("/api/v1/auth")
	{
		// Login endpoint - kullanıcı adı ve şifre ile giriş yapıp JWT token alıyoruz
		auth.POST("/login", func(c *gin.Context) {
			var req LoginRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			// Admin bilgilerini environment'tan alıyoruz
			adminUsername := getEnv("ADMIN_USERNAME", "admin")
			adminPassword := getEnv("ADMIN_PASSWORD", "admin123")

			if req.Username == adminUsername && req.Password == adminPassword {
				user := &User{
					ID:       "1",
					Username: req.Username,
					Role:     "admin",
				}

				token, expiresAt, err := GenerateToken(user)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
					return
				}

				c.JSON(http.StatusOK, TokenResponse{
					Token:     token,
					ExpiresAt: expiresAt,
				})
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		})

		// Token doğrulama endpoint'i - token geçerli mi kontrol ediyoruz
		auth.GET("/verify", JWTAuthMiddleware(), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"valid":    true,
				"userId":   c.GetString("userId"),
				"username": c.GetString("username"),
				"role":     c.GetString("role"),
			})
		})
	}

	// Driver servisine giden route'lar - bunlar JWT ile korunuyor
	driverRoutes := r.Group("/api/v1/drivers")
	driverRoutes.Use(JWTAuthMiddleware())
	{
		driverRoutes.Any("", ProxyMiddleware(driverServiceURL))
		driverRoutes.Any("/*path", ProxyMiddleware(driverServiceURL))
	}

	log.Printf("API Gateway starting on %s", port)
	log.Printf("Driver Service URL: %s", driverServiceURL)

	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start API Gateway: %v", err)
	}
}
