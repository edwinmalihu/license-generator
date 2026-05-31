package validator

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/edwinmalihu/license-generator/backend/internal/config"
	"github.com/edwinmalihu/license-generator/backend/internal/response"
)

type Handler struct {
	db  *sql.DB
	cfg *config.Config
}

type ValidateRequest struct {
	LicenseKey       string `json:"license_key"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

type ActivateRequest struct {
	LicenseKey       string `json:"license_key"`
	DeviceFingerprint string `json:"device_fingerprint"`
	ClientName       string `json:"client_name"`
}

type TrialRequest struct {
	DeviceFingerprint string `json:"device_fingerprint"`
	ClientName        string `json:"client_name"`
	TrialCount        int    `json:"trial_count"`
}

func NewHandler(db *sql.DB, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	var req ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.LicenseKey == "" || req.DeviceFingerprint == "" {
		response.Error(w, http.StatusBadRequest, "license_key and device_fingerprint are required")
		return
	}

	var tier string
	var isUsed bool
	var usedByDevice sql.NullString
	var durationDays int
	var clientName sql.NullString
	var createdAt time.Time

	err := h.db.QueryRow(
		"SELECT tier, is_used, used_by_device, duration_days, client_name, created_at FROM license_keys WHERE license_key = ?",
		req.LicenseKey,
	).Scan(&tier, &isUsed, &usedByDevice, &durationDays, &clientName, &createdAt)

	if err == sql.ErrNoRows {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"valid":      false,
			"tier":       "",
			"expires_at": "",
			"message":    "License key not found",
		})
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if isUsed && usedByDevice.Valid && usedByDevice.String != req.DeviceFingerprint {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"valid":      false,
			"tier":       "",
			"expires_at": "",
			"message":    "License key already used by another device",
		})
		return
	}

	if !isUsed {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"valid":      false,
			"tier":       "",
			"expires_at": "",
			"message":    "License not yet active",
		})
		return
	}

	expiresAt := createdAt.AddDate(0, 0, durationDays)
	if time.Now().After(expiresAt) {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"valid":      false,
			"tier":       tier,
			"expires_at": expiresAt.Format(time.RFC3339),
			"message":    "License expired",
		})
		return
	}

	clientNameStr := ""
	if clientName.Valid {
		clientNameStr = clientName.String
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"valid":      true,
		"tier":       tier,
		"expires_at": expiresAt.Format(time.RFC3339),
		"client_name": clientNameStr,
		"message":    "",
	})
}

func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	var req ActivateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.LicenseKey == "" || req.DeviceFingerprint == "" {
		response.Error(w, http.StatusBadRequest, "license_key and device_fingerprint are required")
		return
	}

	var tier string
	var isUsed bool
	var usedByDevice sql.NullString
	var durationDays int
	var clientName sql.NullString
	var createdAt time.Time

	err := h.db.QueryRow(
		"SELECT tier, is_used, used_by_device, duration_days, client_name, created_at FROM license_keys WHERE license_key = ?",
		req.LicenseKey,
	).Scan(&tier, &isUsed, &usedByDevice, &durationDays, &clientName, &createdAt)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "License key not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if isUsed && usedByDevice.Valid && usedByDevice.String != req.DeviceFingerprint {
		response.Error(w, http.StatusConflict, "License key already used by another device")
		return
	}

	if isUsed {
		response.Error(w, http.StatusConflict, "License key already activated")
		return
	}

	_, err = h.db.Exec(
		"UPDATE license_keys SET is_used = TRUE, used_by_device = ?, used_at = NOW(), client_name = COALESCE(NULLIF(?, ''), client_name) WHERE license_key = ?",
		req.DeviceFingerprint, req.ClientName, req.LicenseKey,
	)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to activate license")
		return
	}

	_, _ = h.db.Exec(
		"INSERT INTO license_history (license_key, device_fingerprint, client_name, action, tier, expires_at) VALUES (?, ?, ?, 'activate', ?, ?)",
		req.LicenseKey, req.DeviceFingerprint, req.ClientName, tier, createdAt.AddDate(0, 0, durationDays),
	)

	response.Success(w, "License activated successfully", map[string]interface{}{
		"tier":       tier,
		"expires_at": createdAt.AddDate(0, 0, durationDays).Format(time.RFC3339),
	})
}

func (h *Handler) Trial(w http.ResponseWriter, r *http.Request) {
	var req TrialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.DeviceFingerprint == "" {
		response.Error(w, http.StatusBadRequest, "device_fingerprint is required")
		return
	}

	if req.TrialCount >= 2 {
		response.Error(w, http.StatusForbidden, "Maximum trial count reached (2). Please purchase an enterprise license.")
		return
	}

	key := generateTrialKey()

	_, err := h.db.Exec(
		"INSERT INTO license_keys (license_key, tier, duration_days, is_used, used_by_device, used_at, client_name) VALUES (?, 'trial', 7, TRUE, ?, NOW(), ?)",
		key, req.DeviceFingerprint, req.ClientName,
	)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create trial license")
		return
	}

	expiresAt := time.Now().AddDate(0, 0, 7)

	_, _ = h.db.Exec(
		"INSERT INTO license_history (license_key, device_fingerprint, client_name, action, tier, expires_at) VALUES (?, ?, ?, 'trial', 'trial', ?)",
		key, req.DeviceFingerprint, req.ClientName, expiresAt,
	)

	response.Created(w, "Trial started successfully", map[string]interface{}{
		"license_key":  key,
		"tier":         "trial",
		"expires_at":   expiresAt.Format(time.RFC3339),
		"trial_count":  req.TrialCount + 1,
	})
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		response.Error(w, http.StatusBadRequest, "key query parameter is required")
		return
	}

	var tier string
	var isUsed bool
	var usedByDevice sql.NullString
	var clientName sql.NullString
	var durationDays int
	var createdAt time.Time

	err := h.db.QueryRow(
		"SELECT tier, is_used, used_by_device, duration_days, client_name, created_at FROM license_keys WHERE license_key = ?",
		key,
	).Scan(&tier, &isUsed, &usedByDevice, &durationDays, &clientName, &createdAt)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "License key not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	expiresAt := createdAt.AddDate(0, 0, durationDays)
	status := "inactive"
	if isUsed {
		if time.Now().After(expiresAt) {
			status = "expired"
		} else {
			status = "active"
		}
	}

	clientNameStr := ""
	if clientName.Valid {
		clientNameStr = clientName.String
	}
	deviceStr := ""
	if usedByDevice.Valid {
		deviceStr = usedByDevice.String
	}

	response.Success(w, "", map[string]interface{}{
		"key":                key,
		"tier":               tier,
		"client_name":        clientNameStr,
		"device_fingerprint": deviceStr,
		"is_used":            isUsed,
		"starts_at":          createdAt.Format(time.RFC3339),
		"expires_at":         expiresAt.Format(time.RFC3339),
		"status":             status,
	})
}

func generateTrialKey() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		time.Sleep(1)
	}
	return "TRIAL-" + string(b)
}
