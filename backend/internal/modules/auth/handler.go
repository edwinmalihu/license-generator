package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/edwinmalihu/license-generator/backend/internal/config"
	"github.com/edwinmalihu/license-generator/backend/internal/response"
)

type Handler struct {
	db  *sql.DB
	cfg *config.Config
}

type Admin struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	Admin     Admin  `json:"admin"`
}

type contextKey struct{}

func NewHandler(db *sql.DB, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	var admin Admin
	var passwordHash string

	err := h.db.QueryRow(
		"SELECT id, username, full_name, password_hash FROM admins WHERE username = ? AND is_active = TRUE AND deleted_at IS NULL",
		req.Username,
	).Scan(&admin.ID, &admin.Username, &admin.FullName, &passwordHash)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if !checkPassword(req.Password, passwordHash) {
		response.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	token, expiresAt, err := h.generateToken(admin.ID, admin.Username)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	response.Success(w, "Login successful", TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt.Format(time.RFC3339),
		Admin:     admin,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	admin := GetAdminFromContext(r)
	if admin == nil {
		response.Error(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	response.Success(w, "", admin)
}

func (h *Handler) generateToken(adminID int64, username string) (string, time.Time, error) {
	expiresAt := time.Now().Add(24 * time.Hour)

	payload := fmt.Sprintf("%d:%s:%d", adminID, username, expiresAt.Unix())
	mac := hmac.New(sha256.New, []byte(h.cfg.JWTSecret))
	mac.Write([]byte(payload))
	signature := hex.EncodeToString(mac.Sum(nil))

	token := payload + ":" + signature
	return token, expiresAt, nil
}

func checkPassword(password, hash string) bool {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:]) == hash
}

func HashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
}

func AuthMiddleware(cfg *config.Config, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Error(w, http.StatusUnauthorized, "Authorization header required")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			response.Error(w, http.StatusUnauthorized, "Bearer token required")
			return
		}

		parts := strings.SplitN(token, ":", 4)
		if len(parts) != 4 {
			response.Error(w, http.StatusUnauthorized, "Invalid token format")
			return
		}

		payload := parts[0] + ":" + parts[1] + ":" + parts[2]
		signature := parts[3]

		mac := hmac.New(sha256.New, []byte(cfg.JWTSecret))
		mac.Write([]byte(payload))
		expectedSig := hex.EncodeToString(mac.Sum(nil))

		if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
			response.Error(w, http.StatusUnauthorized, "Invalid token signature")
			return
		}

		parts2 := strings.SplitN(payload, ":", 3)
		if len(parts2) != 3 {
			response.Error(w, http.StatusUnauthorized, "Invalid token payload")
			return
		}

		expiresAtUnix, _ := strconv.ParseInt(parts2[2], 10, 64)
		expiresAt := time.Unix(expiresAtUnix, 0)
		if time.Now().After(expiresAt) {
			response.Error(w, http.StatusUnauthorized, "Token expired")
			return
		}

		adminID, _ := strconv.ParseInt(parts2[0], 10, 64)
		admin := &Admin{
			ID:       adminID,
			Username: parts2[1],
		}

		ctx := context.WithValue(r.Context(), contextKey{}, admin)
		next(w, r.WithContext(ctx))
	}
}

func GetAdminFromContext(r *http.Request) *Admin {
	val := r.Context().Value(contextKey{})
	if val == nil {
		return nil
	}
	return val.(*Admin)
}
