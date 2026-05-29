# License Generator — Rencana Technis

## Overview

Sistem untuk generate, validasi, dan monitor license key untuk aplikasi SIAKAD. Terdiri dari 2 komponen:
1. **Backend API** — Generate key, validasi, monitor
2. **Frontend Dashboard** — Admin panel untuk manage licenses

## Arsitektur

```
┌──────────────────────────────────────────────────┐
│         LICENSE GENERATOR + MONITORING            │
│                                                   │
│  ┌─────────────────┐  ┌───────────────────────┐  │
│  │ License API     │  │ Dashboard Monitoring  │  │
│  │ POST /validate  │  │ - List semua client   │  │
│  │ POST /activate  │  │ - Status & expiry     │  │
│  │ POST /trial     │  │ - History activate    │  │
│  │ GET  /status    │  │ - Generate key        │  │
│  └─────────────────┘  └───────────────────────┘  │
└──────────────────────────────────────────────────┘
                        │
                        │ REST API
                        ▼
┌──────────────────────────────────────────────────┐
│                SIAKAD (Client)                    │
│  Install → Trial 7 hari (2x max)                 │
│  Activate → call API → OK → Simpan lokal         │
│  Login → cek local license → expired? → block    │
│  Alert H-30 → Banner warning                     │
│  Expired → Redirect ke /license                  │
└──────────────────────────────────────────────────┘
```

## Tech Stack

| Komponen | Teknologi |
|----------|-----------|
| Backend | Go 1.23, MySQL 8.0 |
| Frontend | React 19, TypeScript, Vite 8 |
| Database | MySQL 8.0 |
| Auth | HMAC-SHA256 token |
| Deployment | Docker, Fly.io |

## Database Schema

### Table: `admins`

```sql
CREATE TABLE admins (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  username VARCHAR(50) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  full_name VARCHAR(150) NOT NULL,
  is_active BOOLEAN DEFAULT TRUE,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_admins_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### Table: `license_keys`

```sql
CREATE TABLE license_keys (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  license_key VARCHAR(100) NOT NULL,
  tier ENUM('trial', 'enterprise') NOT NULL,
  duration_days INT NOT NULL,
  is_used BOOLEAN DEFAULT FALSE,
  used_by_device VARCHAR(255) DEFAULT NULL,
  used_at DATETIME DEFAULT NULL,
  client_name VARCHAR(200) DEFAULT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_license_keys_key (license_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### Table: `license_history`

```sql
CREATE TABLE license_history (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  license_key VARCHAR(100) NOT NULL,
  device_fingerprint VARCHAR(255) NOT NULL,
  client_name VARCHAR(200) DEFAULT NULL,
  action ENUM('activate', 'trial', 'renew', 'validate') NOT NULL,
  tier ENUM('trial', 'enterprise') NOT NULL,
  expires_at DATETIME NOT NULL,
  ip_address VARCHAR(45) DEFAULT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_license_history_key (license_key),
  KEY idx_license_history_device (device_fingerprint)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### Table: `installed_licenses` (di SIAKAD Client)

```sql
CREATE TABLE installed_licenses (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  license_key VARCHAR(100) NOT NULL,
  tier ENUM('trial', 'enterprise') NOT NULL,
  device_fingerprint VARCHAR(255) NOT NULL,
  starts_at DATETIME NOT NULL,
  expires_at DATETIME NOT NULL,
  trial_count INT DEFAULT 0,
  last_alert_at DATETIME DEFAULT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

## API Specification

### License Generator API

#### POST /api/validate
Validasi license key dari SIAKAD client.

**Request:**
```json
{
  "license_key": "ENT-XXXXXXXXXXXXXXXX",
  "device_fingerprint": "sma-jakarta-001-a1b2c3d4"
}
```

**Response Success:**
```json
{
  "valid": true,
  "tier": "enterprise",
  "expires_at": "2027-05-30T00:00:00Z",
  "client_name": "SMA Negeri 1 Jakarta",
  "message": ""
}
```

**Response Invalid:**
```json
{
  "valid": false,
  "tier": "",
  "expires_at": "",
  "client_name": "",
  "message": "License key not found"
}
```

**Possible messages:**
- `License key not found`
- `License key already used by another device`
- `License expired`
- `License not yet active`

#### POST /api/activate
Aktifkan license key oleh SIAKAD client.

**Request:**
```json
{
  "license_key": "ENT-XXXXXXXXXXXXXXXX",
  "device_fingerprint": "sma-jakarta-001-a1b2c3d4",
  "client_name": "SMA Negeri 1 Jakarta"
}
```

**Response Success:**
```json
{
  "success": true,
  "tier": "enterprise",
  "expires_at": "2027-05-30T00:00:00Z",
  "message": "License activated successfully"
}
```

**Response Error:**
```json
{
  "success": false,
  "tier": "",
  "expires_at": "",
  "message": "License key already used by another device"
}
```

#### POST /api/trial
Generate trial license baru.

**Request:**
```json
{
  "device_fingerprint": "sma-jakarta-001-a1b2c3d4",
  "client_name": "SMA Negeri 1 Jakarta",
  "trial_count": 1
}
```

**Response:**
```json
{
  "success": true,
  "license_key": "TRIAL-XXXXXXXX",
  "tier": "trial",
  "expires_at": "2026-06-06T00:00:00Z",
  "trial_count": 1,
  "message": "Trial started successfully"
}
```

**Validation:** `trial_count` maksimal 2. Jika sudah 2, return error.

#### GET /api/status?key=XXXX
Cek status license.

**Response:**
```json
{
  "key": "ENT-XXXXXXXXXXXXXXXX",
  "tier": "enterprise",
  "client_name": "SMA Negeri 1 Jakarta",
  "device_fingerprint": "sma-jakarta-001-a1b2c3d4",
  "is_used": true,
  "starts_at": "2026-05-30T00:00:00Z",
  "expires_at": "2027-05-30T00:00:00Z",
  "status": "active"
}
```

### Admin API (Dashboard)

#### POST /api/admin/login
Login admin.

**Request:**
```json
{
  "username": "admin",
  "password": "admin123"
}
```

#### GET /api/admin/licenses
List semua licenses dengan filter.

**Query params:** `?tier=enterprise&status=active&page=1&limit=20`

#### GET /api/admin/licenses/:id
Detail 1 license.

#### POST /api/admin/licenses/generate
Generate license key baru.

**Request:**
```json
{
  "tier": "enterprise",
  "count": 5,
  "client_name": "SMA Negeri 1 Jakarta"
}
```

**Response:**
```json
{
  "success": true,
  "keys": ["ENT-XXXXXXXXXXXXXXXX", "ENT-YYYYYYYYYYYYYYYY"],
  "message": "5 keys generated"
}
```

#### GET /api/admin/history
List history activations.

**Query params:** `?key=XXXX&device=XXX&page=1&limit=20`

#### GET /api/admin/dashboard
Stats overview.

**Response:**
```json
{
  "total_keys": 150,
  "active_keys": 45,
  "trial_keys": 12,
  "expired_keys": 8,
  "recent_activations": [...]
}
```

## Device Fingerprint

Kombinasi dari:
```
hostname + "-" + first-8-chars-MAC + "-" + random-4-chars
```

Contoh: `sma-jakarta-001-a1b2c3d4`

Di SIAKAD client, fingerprint di-generate saat install pertama kali dan disimpan di `installed_licenses` table.

## License Key Format

| Tier | Format | Contoh |
|------|--------|--------|
| Trial | `TRIAL-{8 random alphanumeric}` | `TRIAL-A1B2C3D4` |
| Enterprise | `ENT-{16 random alphanumeric}` | `ENT-A1B2C3D4E5F6G7H8` |

## SIAKAD Client Flow

### Saat Install (Fresh)
1. Cek `installed_licenses` table kosong
2. Call `POST /api/trial` → dapat `TRIAL-XXXX`
3. Simpan ke `installed_licenses` dengan `trial_count=1`
4. User bisa akses semua fitur selama 7 hari

### Saat Login
1. Cek `installed_licenses` table
2. Jika tidak ada → redirect ke `/license`
3. Jika ada, cek `expires_at`:
   - Masih aktif → lanjut
   - H-30 s/d H-0 → tampilkan alert
   - Expired → redirect ke `/license`
4. Cek `trial_count`:
   - < 2 → tampilkan opsi trial baru
   - >= 2 → hanya opsi enterprise

### Saat Activate Key
1. User input enterprise key di halaman `/license`
2. POST `/api/validate` → cek key valid & belum dipakai
3. POST `/api/activate` → tandai key sudah dipakai
4. Update `installed_licenses` dengan key baru
5. `expires_at` = now + 1 tahun

## File Structure

```
license-generator/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── app/app.go
│   │   ├── config/config.go
│   │   ├── database/mysql.go
│   │   ├── httpserver/server.go
│   │   ├── response/json.go
│   │   └── modules/
│   │       ├── auth/            → Admin login
│   │       ├── generator/       → Generate key
│   │       ├── validator/       → Validate + activate key
│   │       └── monitor/         → Dashboard data
│   ├── go.mod
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── pages/
│   │   │   ├── LoginPage.tsx
│   │   │   ├── DashboardPage.tsx    → Stats overview
│   │   │   ├── LicensesPage.tsx     → List & manage licenses
│   │   │   ├── GeneratePage.tsx     → Generate new keys
│   │   │   └── HistoryPage.tsx      → Activation history
│   │   └── ...
│   ├── Dockerfile
│   └── nginx.conf
├── db/
│   ├── schema.sql
│   └── seed.sql
├── Dockerfile.mysql
├── deployment/
│   ├── docker-compose.yml
│   └── fly.toml
└── README.md
```

## Implementation Phases

### Phase 1: Backend Core (3-4 hari)
- [ ] Setup project structure (go mod, config, db connection)
- [ ] Buat schema.sql (admins, license_keys, license_history)
- [ ] Buat seed.sql (admin user default)
- [ ] Implement auth module (admin login/logout)
- [ ] Implement generator module (generate key)
- [ ] Implement validator module (validate, activate, trial)
- [ ] Implement monitor module (dashboard, list, history)
- [ ] Dockerfile backend

### Phase 2: Frontend (2-3 hari)
- [ ] Setup React + Vite + TypeScript
- [ ] Buat login page
- [ ] Buat dashboard page (stats overview)
- [ ] Buat licenses page (list + filter)
- [ ] Buat generate page (form generate key)
- [ ] Buat history page (activation history)
- [ ] Dockerfile frontend + nginx

### Phase 3: Integration & Deployment (2 hari)
- [ ] Integration testing (SIAKAD ↔ Generator)
- [ ] Docker Compose setup
- [ ] Fly.io deployment
- [ ] README documentation

### Phase 4: SIAKAD Client Changes (1-2 hari)
- [ ] Buat `licenses` table migration
- [ ] Buat license module (repository, handler, middleware)
- [ ] Buat license check client (call Generator API)
- [ ] Tambah license middleware ke semua module
- [ ] Buat `/license` page di frontend
- [ ] Update auth flow (cek license saat login)
- [ ] Alert system (H-30 warning)

**Total estimasi: 8-11 hari**

## Security Considerations

1. **License key hashing** — Simpan hash di DB, bukan plain text
2. **Rate limiting** — Batasi request validate/activate per IP
3. **API secret** — SIAKAD client perlu API key untuk akses Generator API
4. **HTTPS** — Semua komunikasi harus HTTPS
5. **Input validation** — Sanitize semua input dari client

## Deployment

### License Generator
```bash
# Local
cd deployment && podman compose up -d

# Fly.io
fly deploy --config deployment/fly-mysql.toml -a license-mysql
fly deploy --config deployment/fly-backend.toml -a license-backend
fly deploy --config deployment/fly-frontend.toml -a license-frontend
```

### SIAKAD Client
```bash
# Tambah migration ke SIAKAD
# Update backend dengan license module
# Update frontend dengan /license page
```
