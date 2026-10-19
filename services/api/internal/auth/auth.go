package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/store"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	Store     *store.Store
	JWTSecret []byte
}

type Claims struct {
	UserID     string `json:"uid"`
	Role       string `json:"role"`
	EmployeeID string `json:"eid,omitempty"`
	jwt.RegisteredClaims
}

type User struct {
	ID           uuid.UUID
	EmployeeCode string
	Mobile       string
	FullName     string
	Role         string
	EmployeeID   *uuid.UUID
}

func (s *Service) db(c *gin.Context) *gorm.DB {
	return s.Store.DB.WithContext(c.Request.Context())
}

func (s *Service) Login(c *gin.Context) {
	var body struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Identifier == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "identifier and password required"})
		return
	}
	id := strings.TrimSpace(body.Identifier)
	var rec models.User
	err := s.db(c).Preload("Employee").
		Where("is_active = ? AND (mobile = ? OR employee_code = ?)", true, id, id).
		First(&rec).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(body.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	u := principal(rec)
	access, err := s.signAccess(u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	refresh, err := s.issueRefresh(c, u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accessToken": access, "refreshToken": refresh, "user": publicUser(u)})
}

func (s *Service) Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refreshToken required"})
		return
	}
	sum := sha256.Sum256([]byte(body.RefreshToken))
	hash := hex.EncodeToString(sum[:])
	var sess models.RefreshSession
	if err := s.db(c).Where("token_hash = ? AND revoked_at IS NULL", hash).First(&sess).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}
	if time.Now().After(sess.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}
	now := time.Now()
	_ = s.db(c).Model(&sess).Update("revoked_at", now).Error

	var rec models.User
	if err := s.db(c).Preload("Employee").Where("id = ? AND is_active = ?", sess.UserID, true).First(&rec).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	u := principal(rec)
	access, err := s.signAccess(u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	next, err := s.issueRefresh(c, u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accessToken": access, "refreshToken": next, "user": publicUser(u)})
}

func (s *Service) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": publicUser(MustUser(c))})
}

func (s *Service) Logout(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refreshToken"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.RefreshToken != "" {
		sum := sha256.Sum256([]byte(body.RefreshToken))
		now := time.Now()
		_ = s.db(c).Model(&models.RefreshSession{}).
			Where("token_hash = ?", hex.EncodeToString(sum[:])).
			Update("revoked_at", now).Error
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Service) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		claims := &Claims{}
		tok, err := jwt.ParseWithClaims(strings.TrimPrefix(h, "Bearer "), claims, func(t *jwt.Token) (any, error) {
			return s.JWTSecret, nil
		})
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		var rec models.User
		if err := s.Store.DB.WithContext(c.Request.Context()).Where("id = ?", uid).First(&rec).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		u := User{ID: rec.ID, Role: rec.Role, EmployeeCode: rec.EmployeeCode, Mobile: rec.Mobile, FullName: rec.FullName}
		if claims.EmployeeID != "" {
			if id, err := uuid.Parse(claims.EmployeeID); err == nil {
				u.EmployeeID = &id
			}
		}
		c.Set("user", u)
		c.Request = c.Request.WithContext(models.WithActor(c.Request.Context(), u.ID))
		c.Next()
	}
}

func MustUser(c *gin.Context) User {
	v, _ := c.Get("user")
	u, _ := v.(User)
	return u
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		role := MustUser(c).Role
		if IsAdmin(role) {
			c.Next()
			return
		}
		if _, ok := allowed[role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func IsAdmin(role string) bool {
	return role == "admin" || role == "owner"
}

func (s *Service) signAccess(u User) (string, error) {
	eid := ""
	if u.EmployeeID != nil {
		eid = u.EmployeeID.String()
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID:     u.ID.String(),
		Role:       u.Role,
		EmployeeID: eid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	return t.SignedString(s.JWTSecret)
}

func (s *Service) issueRefresh(c *gin.Context, userID uuid.UUID) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	raw := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	sess := models.RefreshSession{
		UserID:    userID,
		TokenHash: hex.EncodeToString(sum[:]),
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
	return raw, s.db(c).Create(&sess).Error
}

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

func principal(rec models.User) User {
	u := User{ID: rec.ID, EmployeeCode: rec.EmployeeCode, Mobile: rec.Mobile, FullName: rec.FullName, Role: rec.Role}
	if rec.Employee != nil {
		u.EmployeeID = &rec.Employee.ID
	}
	return u
}

func publicUser(u User) gin.H {
	h := gin.H{
		"id": u.ID, "employeeCode": u.EmployeeCode, "mobile": u.Mobile, "fullName": u.FullName, "role": u.Role,
	}
	if u.EmployeeID != nil {
		h["employeeId"] = u.EmployeeID
	}
	return h
}
