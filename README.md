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

1. Clone repository atau download project
2. Install dependencies:
```bash
go mod download
```

3. Jalankan aplikasi:
```bash
go run main.go
```

4. Buka browser dan akses `http://localhost:8080`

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