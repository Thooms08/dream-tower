# DreamTower Backend

Backend autentikasi untuk game DreamTower, dibangun dengan **Go (Gin)** + **GORM** + **Google OAuth2** + **JWT**.

---

## Struktur Folder

```
backend/
├── cmd/
│   └── main.go                  # Entry point aplikasi
├── config/
│   ├── database.go              # Koneksi & migrasi database
│   ├── oauth.go                 # Konfigurasi Google OAuth2
│   └── env.go                   # Load & validasi environment variables
├── controller/
│   ├── auth_controller.go       # Handler endpoint autentikasi
│   └── user_controller.go       # Handler endpoint user
├── model/
│   ├── user.go                  # Model tabel users
│   └── oauth_account.go         # Model tabel oauth_accounts
├── middleware/
│   ├── auth_middleware.go       # Validasi JWT
│   ├── cors_middleware.go       # CORS headers
│   └── rate_limit_middleware.go # Rate limiting sederhana
├── repository/
│   ├── user_repository.go       # Query database untuk User
│   └── oauth_repository.go      # Query database untuk OAuthAccount
├── service/
│   ├── auth_service.go          # Business logic autentikasi
│   └── oauth_service.go         # Business logic Google OAuth2
├── routes/
│   └── api.go                   # Definisi semua route API
├── utils/
│   ├── jwt.go                   # Generate, validate, refresh JWT
│   ├── response.go              # Helper response JSON standar
│   └── validator.go             # Helper validasi input
├── storage/                     # Folder untuk file upload (future)
├── .env                         # Environment variables (jangan di-commit)
├── .env.example                 # Template environment variables
├── .htaccess                    # Konfigurasi Apache reverse proxy
├── go.mod
└── go.sum
```

---

## Prasyarat

- Go 1.22+
- MySQL 8.0+
- Akun Google Cloud (untuk OAuth2)

---

## Instalasi

### 1. Clone & masuk ke folder backend

```bash
cd dreamtower/backend
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Buat database MySQL

Jalankan perintah berikut di MySQL client:

```sql
CREATE DATABASE loby_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE late_db  CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE admin_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. Konfigurasi environment

```bash
cp .env.example .env
```

Edit file `.env` dan isi semua nilai yang diperlukan (lihat bagian **Konfigurasi Google OAuth** di bawah).

---

## Konfigurasi Google OAuth2

1. Buka [Google Cloud Console](https://console.cloud.google.com/)
2. Buat project baru atau pilih project yang ada
3. Aktifkan **Google+ API** atau **Google Identity API**
4. Buka **APIs & Services → Credentials**
5. Klik **Create Credentials → OAuth 2.0 Client IDs**
6. Pilih **Web application**
7. Tambahkan **Authorized redirect URIs**:
   - Development: `http://localhost:8080/api/auth/google/callback`
   - Production: `https://yourdomain.com/api/auth/google/callback`
8. Salin **Client ID** dan **Client Secret** ke file `.env`:

```env
GOOGLE_CLIENT_ID=your_client_id_here
GOOGLE_CLIENT_SECRET=your_client_secret_here
GOOGLE_REDIRECT_URL=http://localhost:8080/api/auth/google/callback
```

---

## Menjalankan Project

```bash
go run cmd/main.go
```

Server akan berjalan di `http://localhost:8080`.

Migrasi database dijalankan **otomatis** saat server pertama kali start.

---

## Endpoint API

| Method | Endpoint                      | Auth | Deskripsi                          |
|--------|-------------------------------|------|------------------------------------|
| GET    | `/api/auth/google`            | ❌   | Dapatkan URL login Google          |
| GET    | `/api/auth/google/callback`   | ❌   | Callback OAuth dari Google         |
| POST   | `/api/auth/refresh`           | ❌   | Refresh JWT token                  |
| POST   | `/api/auth/logout`            | ✅   | Logout                             |
| GET    | `/api/auth/me`                | ✅   | Info user yang sedang login        |
| GET    | `/api/user/profile`           | ✅   | Profil lengkap user                |
| GET    | `/health`                     | ❌   | Health check server                |

---

## Testing dengan Postman

### 1. Dapatkan URL Login Google

```
GET http://localhost:8080/api/auth/google
```

Response:
```json
{
  "success": true,
  "message": "Google OAuth URL generated",
  "data": {
    "url": "https://accounts.google.com/o/oauth2/auth?..."
  }
}
```

Buka URL tersebut di browser untuk login dengan Google.

### 2. Callback (otomatis dari Google)

```
GET http://localhost:8080/api/auth/google/callback?code=...&state=...
```

Response:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@gmail.com",
      "avatar_url": "https://...",
      "is_active": true
    }
  }
}
```

### 3. Gunakan Token untuk Request Terproteksi

Tambahkan header:
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 4. Refresh Token

```
POST http://localhost:8080/api/auth/refresh
Content-Type: application/json

{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### 5. Logout

```
POST http://localhost:8080/api/auth/logout
Authorization: Bearer <token>
```

---

## Integrasi dengan Godot Engine (GDScript)

### Setup HTTPRequest Node

Tambahkan node `HTTPRequest` ke scene utama.

### Script Autentikasi

```gdscript
extends Node

const BASE_URL = "http://localhost:8080/api"
var jwt_token: String = ""

# ── Langkah 1: Minta URL login Google ────────────────────────────────────────
func get_google_login_url():
    var http = HTTPRequest.new()
    add_child(http)
    http.request_completed.connect(_on_google_url_received)
    http.request(BASE_URL + "/auth/google", [], HTTPClient.METHOD_GET)

func _on_google_url_received(result, response_code, headers, body):
    var json = JSON.parse_string(body.get_string_from_utf8())
    if json and json.get("success"):
        var url = json["data"]["url"]
        # Buka URL di browser default
        OS.shell_open(url)

# ── Langkah 2: Setelah callback, kirim token ke game ─────────────────────────
# Godot Web Export: gunakan JavaScript.eval() untuk menangkap redirect
# Godot Desktop: buka local HTTP server kecil untuk menangkap callback

# ── Langkah 3: Simpan token dan gunakan untuk request ────────────────────────
func save_token(token: String):
    jwt_token = token
    # Simpan ke file lokal untuk persistensi
    var file = FileAccess.open("user://auth_token.dat", FileAccess.WRITE)
    file.store_string(token)
    file.close()

func load_token():
    if FileAccess.file_exists("user://auth_token.dat"):
        var file = FileAccess.open("user://auth_token.dat", FileAccess.READ)
        jwt_token = file.get_as_text()
        file.close()

# ── Langkah 4: Request dengan autentikasi ────────────────────────────────────
func get_my_profile():
    var http = HTTPRequest.new()
    add_child(http)
    http.request_completed.connect(_on_profile_received)
    
    var headers = [
        "Authorization: Bearer " + jwt_token,
        "Content-Type: application/json"
    ]
    http.request(BASE_URL + "/auth/me", headers, HTTPClient.METHOD_GET)

func _on_profile_received(result, response_code, headers, body):
    if response_code == 401:
        # Token expired — refresh atau minta login ulang
        refresh_token()
        return
    
    var json = JSON.parse_string(body.get_string_from_utf8())
    if json and json.get("success"):
        var user = json["data"]["user"]
        print("Logged in as: ", user["name"])

# ── Langkah 5: Refresh token ─────────────────────────────────────────────────
func refresh_token():
    var http = HTTPRequest.new()
    add_child(http)
    http.request_completed.connect(_on_token_refreshed)
    
    var headers = ["Content-Type: application/json"]
    var body = JSON.stringify({"token": jwt_token})
    http.request(BASE_URL + "/auth/refresh", headers, HTTPClient.METHOD_POST, body)

func _on_token_refreshed(result, response_code, headers, body):
    var json = JSON.parse_string(body.get_string_from_utf8())
    if json and json.get("success"):
        save_token(json["data"]["token"])
    else:
        # Refresh gagal — minta login ulang
        jwt_token = ""

# ── Langkah 6: Logout ────────────────────────────────────────────────────────
func logout():
    var http = HTTPRequest.new()
    add_child(http)
    
    var headers = [
        "Authorization: Bearer " + jwt_token,
        "Content-Type: application/json"
    ]
    http.request(BASE_URL + "/auth/logout", headers, HTTPClient.METHOD_POST)
    
    # Hapus token lokal
    jwt_token = ""
    if FileAccess.file_exists("user://auth_token.dat"):
        DirAccess.remove_absolute("user://auth_token.dat")
```

### Catatan untuk Web Export (HTML5)

Untuk Godot Web Export, OAuth callback perlu ditangani via JavaScript karena browser tidak bisa redirect ke `localhost`. Gunakan pendekatan:

1. Buka URL Google OAuth di tab baru
2. Setelah callback, Google redirect ke halaman web yang mengirim token ke game via `postMessage`
3. Tangkap `postMessage` di Godot dengan `JavaScriptBridge.eval()`

---

## Keamanan

- **JWT**: Token ditandatangani dengan HMAC-SHA256
- **OAuth State**: Validasi CSRF menggunakan random state token
- **GORM**: Parameterized queries mencegah SQL injection
- **Rate Limiting**: 10 request/menit per IP pada endpoint login
- **Secure Headers**: X-Content-Type-Options, X-Frame-Options, X-XSS-Protection
- **Environment Variables**: Semua secret disimpan di `.env` (tidak di-commit)

---

## Build untuk Production

```bash
go build -o dreamtower-server ./cmd/main.go
./dreamtower-server
```

Pastikan set `APP_ENV=production` di `.env` untuk menonaktifkan debug logs.
