package generator

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/edwinmalihu/license-generator/backend/internal/response"
)

type Handler struct {
	db *sql.DB
}

type GenerateRequest struct {
	Tier       string `json:"tier"`
	Count      int    `json:"count"`
	ClientName string `json:"client_name"`
}

type LicenseKey struct {
	Key        string `json:"key"`
	Tier       string `json:"tier"`
	ClientName string `json:"client_name"`
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Tier != "trial" && req.Tier != "enterprise" {
		response.Error(w, http.StatusBadRequest, "Tier must be 'trial' or 'enterprise'")
		return
	}

	if req.Count < 1 || req.Count > 100 {
		response.Error(w, http.StatusBadRequest, "Count must be between 1 and 100")
		return
	}

	if req.Tier == "trial" && req.Count > 1 {
		response.Error(w, http.StatusBadRequest, "Cannot generate multiple trial keys at once")
		return
	}

	var keys []LicenseKey
	var keyStrings []string

	for i := 0; i < req.Count; i++ {
		key, err := generateKey(req.Tier)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to generate key")
			return
		}

		durationDays := 365
		if req.Tier == "trial" {
			durationDays = 7
		}

		_, err = h.db.Exec(
			"INSERT INTO license_keys (license_key, tier, duration_days, client_name) VALUES (?, ?, ?, ?)",
			key, req.Tier, durationDays, req.ClientName,
		)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to save key")
			return
		}

		keys = append(keys, LicenseKey{
			Key:        key,
			Tier:       req.Tier,
			ClientName: req.ClientName,
		})
		keyStrings = append(keyStrings, key)
	}

	response.Created(w, fmt.Sprintf("%d key(s) generated", req.Count), map[string]interface{}{
		"keys": keys,
	})
}

func generateKey(tier string) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	var prefix string
	var length int

	if tier == "trial" {
		prefix = "TRIAL-"
		length = 8
	} else {
		prefix = "ENT-"
		length = 16
	}

	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}

	return prefix + string(b), nil
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tier := r.URL.Query().Get("tier")
	status := r.URL.Query().Get("status")
	page := parseQueryInt(r, "page", 1)
	limit := parseQueryInt(r, "limit", 20)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := "SELECT id, license_key, tier, duration_days, is_used, used_by_device, used_at, client_name, created_at FROM license_keys WHERE 1=1"
	countQuery := "SELECT COUNT(*) FROM license_keys WHERE 1=1"
	args := []interface{}{}

	if tier != "" {
		query += " AND tier = ?"
		countQuery += " AND tier = ?"
		args = append(args, tier)
	}

	if status == "used" {
		query += " AND is_used = TRUE"
		countQuery += " AND is_used = TRUE"
	} else if status == "unused" {
		query += " AND is_used = FALSE"
		countQuery += " AND is_used = FALSE"
	} else if status == "active" {
		query += " AND is_used = TRUE AND DATE_ADD(created_at, INTERVAL duration_days DAY) > NOW()"
		countQuery += " AND is_used = TRUE AND DATE_ADD(created_at, INTERVAL duration_days DAY) > NOW()"
	} else if status == "expired" {
		query += " AND is_used = TRUE AND DATE_ADD(created_at, INTERVAL duration_days DAY) <= NOW()"
		countQuery += " AND is_used = TRUE AND DATE_ADD(created_at, INTERVAL duration_days DAY) <= NOW()"
	}

	var total int
	h.db.QueryRow(countQuery, args...).Scan(&total)

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to query licenses")
		return
	}
	defer rows.Close()

	type LicenseRow struct {
		ID            int64   `json:"id"`
		Key           string  `json:"key"`
		Tier          string  `json:"tier"`
		DurationDays  int     `json:"duration_days"`
		IsUsed        bool    `json:"is_used"`
		IsExpired     bool    `json:"is_expired"`
		UsedByDevice  *string `json:"used_by_device"`
		UsedAt        *string `json:"used_at"`
		ClientName    *string `json:"client_name"`
		CreatedAt     string  `json:"created_at"`
	}

	var licenses []LicenseRow
	for rows.Next() {
		var l LicenseRow
		var usedAt, createdAt sql.NullTime
		var usedByDevice, clientName sql.NullString

		err := rows.Scan(&l.ID, &l.Key, &l.Tier, &l.DurationDays, &l.IsUsed, &usedByDevice, &usedAt, &clientName, &createdAt)
		if err != nil {
			continue
		}

		if usedAt.Valid {
			s := usedAt.Time.Format("2006-01-02 15:04:05")
			l.UsedAt = &s
		}
		if createdAt.Valid {
			s := createdAt.Time.Format("2006-01-02 15:04:05")
			l.CreatedAt = s
		}
		if usedByDevice.Valid {
			l.UsedByDevice = &usedByDevice.String
		}
		if clientName.Valid {
			l.ClientName = &clientName.String
		}

		// Compute is_expired
		if l.IsUsed && createdAt.Valid {
			expiresAt := createdAt.Time.AddDate(0, 0, l.DurationDays)
			if time.Now().After(expiresAt) {
				l.IsExpired = true
			}
		}

		licenses = append(licenses, l)
	}

	totalPages := total / limit
	if total%limit > 0 {
		totalPages++
	}

	response.Paginated(w, licenses, &response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		response.Error(w, http.StatusBadRequest, "ID is required")
		return
	}

	var l struct {
		ID            int64   `json:"id"`
		Key           string  `json:"key"`
		Tier          string  `json:"tier"`
		DurationDays  int     `json:"duration_days"`
		IsUsed        bool    `json:"is_used"`
		UsedByDevice  *string `json:"used_by_device"`
		UsedAt        *string `json:"used_at"`
		ClientName    *string `json:"client_name"`
		CreatedAt     string  `json:"created_at"`
	}

	var usedAt, createdAt sql.NullTime
	var usedByDevice, clientName sql.NullString

	err := h.db.QueryRow(
		"SELECT id, license_key, tier, duration_days, is_used, used_by_device, used_at, client_name, created_at FROM license_keys WHERE id = ?",
		idStr,
	).Scan(&l.ID, &l.Key, &l.Tier, &l.DurationDays, &l.IsUsed, &usedByDevice, &usedAt, &clientName, &createdAt)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "License not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if usedAt.Valid {
		s := usedAt.Time.Format("2006-01-02 15:04:05")
		l.UsedAt = &s
	}
	if createdAt.Valid {
		s := createdAt.Time.Format("2006-01-02 15:04:05")
		l.CreatedAt = s
	}
	if usedByDevice.Valid {
		l.UsedByDevice = &usedByDevice.String
	}
	if clientName.Valid {
		l.ClientName = &clientName.String
	}

	response.Success(w, "", l)
}

func parseQueryInt(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	var n int
	fmt.Sscanf(val, "%d", &n)
	if n == 0 {
		return defaultVal
	}
	return n
}


