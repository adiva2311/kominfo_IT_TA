# Aplikasi Pengolahan Data

### Untuk Penyeleksian Tenaga Ahli Kominfo 2026

Backend_PORT : 8080 -> localhost:8080
Frontend_PORT : 5501 -> localhost:5501

---

## Teknologi yang Digunakan

- Golang (Echo Framework) — untuk membangun REST API
- GORM - ORM untuk berinteraksi dengan database
- PostgreSQL — untuk penyimpanan data
- JWT (JSON Web Token) — untuk autentikasi pengguna

---

## Struktur Proyek

backend/
├── config/ # Konfigurasi database dan environment
├── controllers/ # Handler untuk setiap endpoint
├── dto/ # Data Transfer Object (request/response struct)
├── middlewares/ # Middleware JWT dan lainnya
├── models/ # Struktur model database
├── repositories/ # Query dan interaksi dengan database
├── routes/ # Inisialisasi routing aplikasi
├── services/ # Logika bisnis utama
├── utils/ # Helper umum (misalnya untuk hashing, response)
├── .env # File konfigurasi environment
├── go.mod / go.sum # Dependency management
└── main.go # Entry point aplikasi

---

## Endpoint API

### User Routes

| Method | Endpoint      | Deskripsi                 | Auth |
| ------ | ------------- | ------------------------- | ---- |
| POST   | /registration | Registrasi user baru      | -    |
| POST   | /login        | Login dan mendapatkan JWT | -    |

### Data Routes

| Method | Endpoint  | Deskripsi              | Auth |
| ------ | --------- | ---------------------- | ---- |
| POST   | /data     | Membuat Data           | ✅   |
| PUT    | /data/:id | Mengubah Data          | ✅   |
| DELETE | /data/:id | Menghapus Data         | ✅   |
| GET    | /data     | Mendapatkan Semua Data | ✅   |

---

## Cara Menjalankan Proyek Secara Lokal

1. Clone repository

```bash
   git clone https://github.com/adiva2311/kominfo_IT_TA.git
   cd kominfo_IT_TA
```

2. Jalankan aplikasi

   ```bash
   go run main.go
   ```

3. Akses API
   Aplikasi akan berjalan di http://localhost:8080

---

## Cara Test REST API Secara Lokal

Setelah menjalankan API-nya, maka diperlukan tools atau cara untuk mengetesnya
Berikut caranya :

1. Bisa menggunakan Postman atau Insomnia
2. Buat Request Collection baru dengan menekan tombol "+Create"
3. Buat HTTP Request Baru dengan menekan tombol +, dan pilih HTTP Request
4. Isi dengan nama yang diinginkan
5. Isi URL dengan HTTP.Method yang ingin digunakan
6. Untuk POST (Create, Register) dan PUT (Update), perlu Body dengan bentuk JSON

---

## Request Body

### Register

```
{
    "username" : "string",
    "email" : "example@gmail.com",
    "password" : "string"
}
```

### Login

```
{
    "email" : "example@gmail.com",
    "password" : "string"
}
```

### Create Data

```
{
	"name": "string",
	"address": "string",
	"ktp": "no-ktp",
	"phone": "no-ponsel"
}
```

### Update Data

```
{
	"name": "string",
	"address": "string",
	"ktp": "no-ktp",
	"phone": "no-ponsel"
}
```

---

## Authentikasi

Untuk AUTENTIKASI, pada tab AUTH, pilih jenis Authentikasi "Bearer Token",
lalu isi dengan token yang sudah didapatkan pada saat Login.

---

## Cara Test Menggunakan Browser

1. Pertama jalankan backend dulu

```
cd backend/
go run main.go
```

2. Lalu jalankan index.html di frontend

```
cd frontend
index.html
```

3. Register
   Isi form username, email, dan password

4. login
   Login menggunakan email dan password yang sudah di daftarkan

5. Bisa langsung menggunakan aplikasi

---
