package monitor

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/edwinmalihu/license-generator/backend/internal/response"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	var totalKeys, activeKeys, trialKeys, expiredKeys, usedKeys int

	h.db.QueryRow("SELECT COUNT(*) FROM license_keys").Scan(&totalKeys)
	h.db.QueryRow("SELECT COUNT(*) FROM license_keys WHERE is_used = TRUE").Scan(&usedKeys)
	h.db.QueryRow("SELECT COUNT(*) FROM license_keys WHERE tier = 'trial'").Scan(&trialKeys)

	h.db.QueryRow(`SELECT COUNT(*) FROM license_keys 
		WHERE is_used = TRUE AND tier = 'enterprise' 
		AND DATE_ADD(created_at, INTERVAL duration_days DAY) > NOW()`).Scan(&activeKeys)

	h.db.QueryRow(`SELECT COUNT(*) FROM license_keys 
		WHERE is_used = TRUE AND DATE_ADD(created_at, INTERVAL duration_days DAY) <= NOW()`).Scan(&expiredKeys)

	rows, err := h.db.Query(`SELECT id, license_key, tier, client_name, device_fingerprint, action, expires_at, created_at 
		FROM license_history ORDER BY created_at DESC LIMIT 10`)
	if err == nil {
		defer rows.Close()
	}

	type HistoryRow struct {
		ID               int64   `json:"id"`
		Key              string  `json:"key"`
		Tier             string  `json:"tier"`
		ClientName       *string `json:"client_name"`
		DeviceFingerprint string  `json:"device_fingerprint"`
		Action           string  `json:"action"`
		ExpiresAt        string  `json:"expires_at"`
		CreatedAt        string  `json:"created_at"`
	}

	var recent []HistoryRow
	if rows != nil {
		for rows.Next() {
			var h HistoryRow
			var expiresAt, createdAt time.Time
			var clientName sql.NullString

			err := rows.Scan(&h.ID, &h.Key, &h.Tier, &clientName, &h.DeviceFingerprint, &h.Action, &expiresAt, &createdAt)
			if err != nil {
				continue
			}

			h.ExpiresAt = expiresAt.Format(time.RFC3339)
			h.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
			if clientName.Valid {
				h.ClientName = &clientName.String
			}
			recent = append(recent, h)
		}
	}

	response.Success(w, "", map[string]interface{}{
		"total_keys":         totalKeys,
		"active_keys":        activeKeys,
		"trial_keys":         trialKeys,
		"expired_keys":       expiredKeys,
		"used_keys":          usedKeys,
		"unused_keys":        totalKeys - usedKeys,
		"recent_activations": recent,
	})
}

func (h *Handler) History(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	device := r.URL.Query().Get("device")
	page := parseQueryInt(r, "page", 1)
	limit := parseQueryInt(r, "limit", 20)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := "SELECT id, license_key, tier, device_fingerprint, client_name, action, expires_at, ip_address, created_at FROM license_history WHERE 1=1"
	countQuery := "SELECT COUNT(*) FROM license_history WHERE 1=1"
	args := []interface{}{}

	if key != "" {
		query += " AND license_key = ?"
		countQuery += " AND license_key = ?"
		args = append(args, key)
	}
	if device != "" {
		query += " AND device_fingerprint = ?"
		countQuery += " AND device_fingerprint = ?"
		args = append(args, device)
	}

	var total int
	h.db.QueryRow(countQuery, args...).Scan(&total)

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to query history")
		return
	}
	defer rows.Close()

	type HistoryRow struct {
		ID               int64   `json:"id"`
		Key              string  `json:"key"`
		Tier             string  `json:"tier"`
		DeviceFingerprint string  `json:"device_fingerprint"`
		ClientName       *string `json:"client_name"`
		Action           string  `json:"action"`
		ExpiresAt        string  `json:"expires_at"`
		IPAddress        *string `json:"ip_address"`
		CreatedAt        string  `json:"created_at"`
	}

	var history []HistoryRow
	for rows.Next() {
		var h HistoryRow
		var expiresAt, createdAt time.Time
		var clientName, ipAddress sql.NullString

		err := rows.Scan(&h.ID, &h.Key, &h.Tier, &h.DeviceFingerprint, &clientName, &h.Action, &expiresAt, &ipAddress, &createdAt)
		if err != nil {
			continue
		}

		h.ExpiresAt = expiresAt.Format(time.RFC3339)
		h.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
		if clientName.Valid {
			h.ClientName = &clientName.String
		}
		if ipAddress.Valid {
			h.IPAddress = &ipAddress.String
		}
		history = append(history, h)
	}

	totalPages := total / limit
	if total%limit > 0 {
		totalPages++
	}

	response.Paginated(w, history, &response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func parseQueryInt(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	var n int
	for _, c := range val {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	if n == 0 {
		return defaultVal
	}
	return n
}
