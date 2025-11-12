# Chat Server Application

Aplikasi chatting server real-time menggunakan Golang dengan WebSocket dan REST API.

## Fitur

- ✅ Real-time messaging menggunakan WebSocket
- ✅ Broadcast pesan ke semua user yang terhubung
- ✅ History pesan (tersimpan 100 pesan terakhir)
- ✅ User management sederhana
- ✅ CORS support
- ✅ Client HTML untuk testing
- ✅ Auto-reconnect pada client
- ✅ Status koneksi real-time

## Struktur Proyek

```
chat-server/
├── go.mod              # Go module dependencies
├── main.go             # Entry point aplikasi
├── models/
│   └── message.go      # Model data pesan dan user
├── handlers/
│   ├── websocket.go    # WebSocket handler
│   └── rest.go         # REST API handler
├── middleware/
│   └── cors.go         # CORS middleware
└── static/
    └── index.html      # Client HTML untuk testing
```

## Instalasi

### Persyaratan Sistem
- **Go 1.21 atau lebih baru** - Unduh di [golang.org](https://golang.org/dl/)
- **Git** (opsional, untuk clone repository) - Unduh di [git-scm.com](https://git-scm.com/)
- **Browser modern** (Chrome, Firefox, Safari, Edge) untuk mengakses client

### Langkah-langkah Instalasi

#### 1. Download Project
**Opsi A: Menggunakan Git (Rekomendasi)**
```bash
# Clone repository
git clone <repository-url>
cd chat-server
```

**Opsi B: Download Manual**
- Download ZIP file dari repository
- Extract ke folder `chat-server`
- Buka terminal/command prompt di folder tersebut

#### 2. Verifikasi Go Installation
```bash
# Cek versi Go
go version

# Pastikan versi 1.21 atau lebih baru
```

#### 3. Install Dependencies
```bash
# Download semua dependencies
go mod download

# Verifikasi dependencies
go mod verify
```

**Dependencies yang akan ter-install:**
- `github.com/gin-gonic/gin v1.9.1` - HTTP web framework
- `github.com/gorilla/websocket v1.5.1` - WebSocket library

#### 4. Jalankan Aplikasi
```bash
# Run aplikasi
go run main.go

# Output yang diharapkan:
# [GIN-debug] GET    /api/messages --> main.main.func1 (3 handlers)
# [GIN-debug] GET    /api/users    --> main.main.func2 (3 handlers)
# [GIN-debug] GET    /api/health   --> main.main.func3 (3 handlers)
# [GIN-debug] GET    /ws           --> main.main.func4 (3 handlers)
# [GIN-debug] GET    /             --> main.main.func5 (3 handlers)
# Server running on port 8080
```

#### 5. Akses Aplikasi
- Buka browser kesayangan Anda
- Akses: `http://localhost:8080`
- Masukkan username untuk mulai chatting
- Bisa buka multiple tab untuk test chatting

### Build Binary (Production)
Untuk membuat executable binary yang bisa dijalankan tanpa Go runtime:

**Windows:**
```bash
go build -o chat-server.exe main.go
# Jalankan: chat-server.exe
```

**Linux/Mac:**
```bash
go build -o chat-server main.go
# Jalankan: ./chat-server
```

**Cross-compile untuk berbagai platform:**
```bash
# Windows 64-bit
GOOS=windows GOARCH=amd64 go build -o chat-server-windows.exe main.go

# Linux 64-bit
GOOS=linux GOARCH=amd64 go build -o chat-server-linux main.go

# Mac 64-bit
GOOS=darwin GOARCH=amd64 go build -o chat-server-mac main.go
```

### Troubleshooting

#### Error: "go: command not found"
**Solusi:** Install Go terlebih dahulu dari [golang.org](https://golang.org/dl/)

#### Error: "cannot find package"
```bash
# Bersihkan module cache
go clean -modcache

# Download ulang dependencies
go mod download
```

#### Error: "port 8080 already in use"
**Solusi:** Ubah port di file [`main.go`](main.go:47) atau matikan aplikasi yang menggunakan port 8080

#### Error koneksi internet saat download dependencies:
```bash
# Gunakan proxy China (jika di wilayah China)
GOPROXY=https://goproxy.cn go mod download

# Atau proxy official
GOPROXY=https://proxy.golang.org go mod download
```

#### Error permission denied (Linux/Mac):
```bash
# Berikan permission execute
chmod +x chat-server
./chat-server
```

### Verifikasi Instalasi
Setelah berhasil running, Anda bisa test:
1. **Health Check:** Buka `http://localhost:8080/api/health`
2. **WebSocket Test:** Buka `http://localhost:8080` dan kirim pesan
3. **API Test:** Buka `http://localhost:8080/api/messages` untuk melihat history

## API Endpoints

### REST API
- `GET /api/messages` - Mendapatkan history pesan
- `GET /api/users` - Mendapatkan list user yang terhubung
- `GET /api/health` - Health check

### WebSocket
- `WS /ws?username={username}` - WebSocket endpoint untuk real-time messaging

## Cara Penggunaan

1. Buka aplikasi di browser
2. Masukkan username untuk join chat
3. Mulai mengirim pesan
4. Pesan akan terkirim secara real-time ke semua user yang terhubung

## Teknologi yang Digunakan

- **Golang** - Bahasa pemrograman utama
- **Gin Framework** - HTTP web framework
- **Gorilla WebSocket** - WebSocket library
- **HTML/CSS/JavaScript** - Client interface

## Konfigurasi

Aplikasi berjalan pada port `8080` secara default. Anda bisa mengubahnya di file [`main.go`](main.go:47).

## Testing

Untuk testing aplikasi:

1. Jalankan server: `go run main.go`
2. Buka beberapa tab browser
3. Masuk dengan username berbeda
4. Kirim pesan dan lihat real-time broadcast

## Pengembangan Lebih Lanjut

Beberapa fitur yang bisa ditambahkan:
- Autentikasi user yang lebih kompleks
- Private messaging
- Room/channel chat
- File sharing
- Emoji support
- Typing indicators
- Message encryption
- Database persistence

## Lisensi

Open source - bebas digunakan dan dimodifikasi.