# Implementasi Autentikasi JWT (JSON Web Token) dengan Go & Gin

Dokumentasi ini adalah panduan lanjutan untuk menambahkan fitur **Registrasi**, **Login**, dan **Proteksi Route** menggunakan JWT pada proyek RESTful API yang sebelumnya hanya memiliki fitur CRUD dasar.

Tutorial ini dirancang untuk pemula yang ingin memahami bagaimana cara mengamankan API di Golang menggunakan framework Gin.

## 📋 Daftar Isi
1. [Persiapan & Instalasi](#1-persiapan--instalasi)
2. [Membuat Model User](#2-membuat-model-user)
3. [Update Konfigurasi Database](#3-update-konfigurasi-database)
4. [Membuat Auth Controller](#4-membuat-auth-controller)
5. [Membuat Middleware (Satpam)](#5-membuat-middleware-satpam)
6. [Routing & Grouping (Main.go)](#6-routing--grouping)
7. [Cara Testing](#7-cara-testing)
8. [Referensi](#8-referensi)

---

## 1. Persiapan & Instalasi

Kita membutuhkan dua library tambahan agar fitur ini berjalan:
1. **Bcrypt**: Untuk mengacak (hashing) password agar aman saat disimpan di database.
2. **Golang-JWT**: Untuk membuat dan memvalidasi token session.

Jalankan perintah ini di terminal proyek Anda:

```bash
go get golang.org/x/crypto/bcrypt
go get github.com/golang-jwt/jwt/v5
```

---

## 2. Membuat Model User

Kita perlu tabel baru untuk menyimpan data pengguna. Buat file `models/user.go`.

> **Catatan Penting:** Perhatikan tag `json:"-"` pada field Password. Ini berfungsi agar password (meskipun sudah di-hash) tidak ikut terkirim kembali ke pengguna saat response API ditampilkan.

**File:** `models/user.go`
```go
package models

import "time"

type User struct {
    Id        int       `gorm:"primaryKey" json:"id"`
    Name      string    `json:"name"`
    Username  string    `gorm:"unique" json:"username"`
    Password  string    `json:"-"` // Password tidak akan ditampilkan di JSON output
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

---

## 3. Update Konfigurasi Database

Agar tabel `users` otomatis dibuat di database MySQL Anda, kita perlu mendaftarkan model tersebut ke AutoMigrate.

**File:** `models/setup.go`
```go
package models

import (
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
    // Pastikan menambahkan ?parseTime=true agar Golang bisa membaca format waktu MySQL
    dsn := "root:@tcp(127.0.0.1:3306)/db_go_api?parseTime=true"
    database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("Failed to connect database")
    }

    // Tambahkan &User{} disini agar tabel dibuat otomatis
    database.AutoMigrate(&Post{}, &User{})

    DB = database
}
```

---

## 4. Membuat Auth Controller

Di sini kita menangani logika bisnis:
- **Register**: Menerima input -> Hash Password -> Simpan ke DB.
- **Login**: Menerima input -> Cek User -> Bandingkan Hash Password -> Generate Token.

Buat file `controllers/authController.go`.

```go
package controllers

import (
    "backend-golang/models"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

// Ganti dengan key yang lebih aman di production (gunakan Environment Variable)
var jwtKey = []byte("rahasia_ilahi") 

type RegisterInput struct {
    Name     string `json:"name" binding:"required"`
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type LoginInput struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
    var input RegisterInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Hash Password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }

    user := models.User{
        Name:     input.Name,
        Username: input.Username,
        Password: string(hashedPassword),
    }

    if err := models.DB.Create(&user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Username already exists"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Registration successful", "data": user})
}

func Login(c *gin.Context) {
    var input LoginInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var user models.User
    if err := models.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username or password"})
        return
    }

    // Validasi Password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username or password"})
        return
    }

    // Generate JWT Token
    expirationTime := time.Now().Add(24 * time.Hour)
    claims := &jwt.MapClaims{
        "id":  user.Id,
        "exp": jwt.NewNumericDate(expirationTime),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString(jwtKey)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": tokenString})
}
```

---

## 5. Membuat Middleware (Satpam)

Middleware berfungsi untuk mencegat request sebelum sampai ke Controller tujuan. Middleware akan memeriksa apakah request membawa header `Authorization: Bearer <token>` yang valid.

Buat folder `middlewares` dan file `middlewares/authMiddleware.go`.

```go
package middlewares

import (
    "fmt"
    "net/http"
    "strings"

    "[github.com/gin-gonic/gin](https://github.com/gin-gonic/gin)"
    "[github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt/v5)"
)

var jwtKey = []byte("rahasia_ilahi")

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is missing"})
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
            }
            return jwtKey, nil
        })

        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
            return
        }

        c.Next()
    }
}
```

---

## 6. Routing & Grouping (Main.go)

Di `main.go`, kita menggunakan teknik **Nested Grouping** agar kode lebih rapi. Kita membagi route menjadi Public (Login/Register) dan Protected (CRUD Posts).

**File:** `main.go`
```go
package main

import (
    "backend-golang/controllers"
    "backend-golang/middlewares"
    "backend-golang/models"

    "[github.com/gin-gonic/gin](https://github.com/gin-gonic/gin)"
)

func main() {
    router := gin.Default()
    models.ConnectDatabase()

    router.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Hello World!"})
    })

    // Group Utama API
    api := router.Group("/api") 
    {
        // === PUBLIC ROUTES ===
        // Tidak perlu token untuk akses
        api.POST("/register", controllers.Register)
        api.POST("/login", controllers.Login)

        // === PROTECTED ROUTES ===
        // Sub-group yang menggunakan Middleware Auth
        // Semua route di bawah ini harus menyertakan Token
        protected := api.Group("/")
        protected.Use(middlewares.AuthMiddleware()) 
        {
            protected.GET("/posts", controllers.FindPosts)
            protected.POST("/posts", controllers.StorePost)
            protected.GET("/posts/:id", controllers.FindPostById)
            protected.PUT("/posts/:id", controllers.UpdatePost)
            protected.DELETE("/posts/:id", controllers.DeletePost)
        }
    }

    router.Run(":3000")
}
```

---

## 7. Cara Testing

Gunakan **Postman** atau tools sejenis.

### A. Register User
* **Method:** `POST`
* **URL:** `http://localhost:3000/api/register`
* **Body (JSON):**
    ```json
    {
        "name": "Lebah Ganteng",
        "username": "lebah_ganteng",
        "password": "rahasia123"
    }
    ```

### B. Login User
* **Method:** `POST`
* **URL:** `http://localhost:3000/api/login`
* **Body (JSON):**
    ```json
    {
        "username": "lebah_ganteng",
        "password": "rahasia123"
    }
    ```
* **Response:** Salin kode `token` yang muncul.

### C. Akses Data (Dengan Token)
* **Method:** `GET`
* **URL:** `http://localhost:3000/api/posts`
* **Auth:** Pilih tab **Authorization** -> Pilih Type **Bearer Token** -> Paste token Anda.
* **Send:** Data berhasil diambil.

---

## 8. Referensi

Untuk eksplorasi lebih lanjut, silakan baca dokumentasi resmi:

* [Gin Web Framework Docs](https://gin-gonic.com/docs/) - Dokumentasi resmi framework Gin.
* [Golang JWT (v5)](https://github.com/golang-jwt/jwt) - Library untuk generate dan validasi token.
* [GORM Guides](https://gorm.io/docs/) - ORM untuk interaksi dengan database.
* [Go Crypto](https://pkg.go.dev/golang.org/x/crypto) - Library kriptografi standar Go.