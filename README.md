# License Generator

Sistem generate, validasi, dan monitor license key untuk SIAKAD.

## Fitur

- Generate license key (Trial 7 hari / Enterprise 1 tahun)
- Validasi & activate key dari SIAKAD client
- Dashboard monitoring untuk melihat semua client
- History activations & perpanjangan

## Tech Stack

- **Backend:** Go 1.23, MySQL 8.0
- **Frontend:** React 19, TypeScript, Vite 8
- **Deployment:** Docker, Fly.io

## Default Credentials

| Username | Password |
|----------|----------|
| admin | admin123 |

## Development

### Backend

```bash
cd backend
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

## License

Proprietary
