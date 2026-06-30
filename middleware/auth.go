package middleware

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"danteshop-be/component/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type FirebaseKeyManager struct {
	keys       map[string]*rsa.PublicKey
	expiration time.Time
	mu         sync.RWMutex
}

var keyManager = &FirebaseKeyManager{
	keys: make(map[string]*rsa.PublicKey),
}

func (km *FirebaseKeyManager) getPublicKey(kid string) (*rsa.PublicKey, error) {
	km.mu.RLock()
	if time.Now().Before(km.expiration) {
		if key, ok := km.keys[kid]; ok {
			km.mu.RUnlock()
			return key, nil
		}
	}
	km.mu.RUnlock()

	km.mu.Lock()
	defer km.mu.Unlock()

	// Double check
	if time.Now().Before(km.expiration) {
		if key, ok := km.keys[kid]; ok {
			return key, nil
		}
	}

	// Fetch keys from Google
	resp, err := http.Get("https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch certificates, status code: %d", resp.StatusCode)
	}

	var certs map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&certs); err != nil {
		return nil, err
	}

	// Parse cache control header to set expiration
	cacheControl := resp.Header.Get("Cache-Control")
	maxAge := 3600 // default 1 hour
	if strings.Contains(cacheControl, "max-age=") {
		parts := strings.Split(cacheControl, "max-age=")
		if len(parts) > 1 {
			seconds := 0
			fmt.Sscanf(parts[1], "%d", &seconds)
			if seconds > 0 {
				maxAge = seconds
			}
		}
	}

	newKeys := make(map[string]*rsa.PublicKey)
	for keyId, certPEM := range certs {
		block, _ := pem.Decode([]byte(certPEM))
		if block == nil {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		pubKey, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			continue
		}
		newKeys[keyId] = pubKey
	}

	km.keys = newKeys
	km.expiration = time.Now().Add(time.Duration(maxAge) * time.Second)

	key, ok := km.keys[kid]
	if !ok {
		return nil, fmt.Errorf("public key not found for kid: %s", kid)
	}
	return key, nil
}

func AuthMiddleware(db *gorm.DB) fiber.Handler {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		projectID = "rizz-tcg" // fallback
	}
	iss := "https://securetoken.google.com/" + projectID
	aud := projectID

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing Authorization header"})
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Authorization header must be Bearer token"})
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			kid, ok := t.Header["kid"].(string)
			if !ok {
				return nil, errors.New("missing kid header")
			}
			return keyManager.getPublicKey(kid)
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired token: " + err.Error()})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token claims"})
		}

		// Verify standard claims
		tokenIss, _ := claims["iss"].(string)
		tokenAud, _ := claims["aud"].(string)
		if tokenIss != iss || tokenAud != aud {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid issuer or audience"})
		}

		uid, _ := claims["sub"].(string)
		if uid == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing sub claim"})
		}

		email, _ := claims["email"].(string)
		c.Locals("uid", uid)
		c.Locals("email", email)

		// Retrieve user from DB with Role preloaded
		var user models.User
		if err := db.Preload("Role").Where("id = ?", uid).First(&user).Error; err != nil {
			// User does not exist in DB yet (e.g. logging in for the first time)
			c.Locals("role", "")
			return c.Next()
		}

		roleName := ""
		if user.Role != nil {
			roleName = user.Role.ID
		}
		c.Locals("role", roleName)

		return c.Next()
	}
}

func RequireRole(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleVal := c.Locals("role")
		if roleVal == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied: missing role"})
		}
		role := roleVal.(string)

		// Check if role is allowed
		for _, r := range allowedRoles {
			if r == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied: insufficient permissions"})
	}
}

func RequireSelfOrAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		uidVal := c.Locals("uid")
		roleVal := c.Locals("role")
		if uidVal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
		uid := uidVal.(string)
		role := ""
		if roleVal != nil {
			role = roleVal.(string)
		}

		if role == "admin" || role == "site-admin" {
			return c.Next()
		}

		paramId := c.Params("id")
		if paramId != "" && paramId == uid {
			return c.Next()
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied: you can only access your own profile"})
	}
}

func RequireSelfBodyOrAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		uidVal := c.Locals("uid")
		roleVal := c.Locals("role")
		if uidVal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
		uid := uidVal.(string)
		role := ""
		if roleVal != nil {
			role = roleVal.(string)
		}

		if role == "admin" || role == "site-admin" {
			return c.Next()
		}

		// Parse body temporarily to check ID
		type bodyID struct {
			ID string `json:"id"`
		}
		req := new(bodyID)
		if err := c.BodyParser(req); err == nil && req.ID == uid {
			return c.Next()
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied: you can only register/save your own profile"})
	}
}
