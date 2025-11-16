package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	models "stockoverview/API/Models"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// --- Context Keys ---
type contextKey string

const (
	stockIDKey     = contextKey("stockID")
	stockBodyKey   = contextKey("stockBody")
	userBodyKey    = contextKey("userBody")
	userContextKey = contextKey("userID")
	userClaimsKey  = contextKey("userClaims")
)

// --- Middleware 1: ParseStockID ---
// Middleware ini mengambil {id} dari URL, mengubahnya ke int,
// dan menyimpannya di context.
func ParseStockID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		if idStr == "" {
			http.Error(w, "Stock ID is required", http.StatusBadRequest)
			return
		}

		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, "Invalid stock ID format", http.StatusBadRequest)
			return
		}

		// Simpan 'id' (int) ke context
		ctx := context.WithValue(r.Context(), stockIDKey, id)

		// Lanjutkan ke handler/middleware berikutnya dengan context baru
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// --- Middleware 2: ValidateStockBody ---
// Middleware ini mem-parsing body JSON ke models.Stock
// dan menyimpannya di context.
func ValidateStockBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var stock models.Stock

		if err := json.NewDecoder(r.Body).Decode(&stock); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// (Opsional) Validasi data di sini
		if stock.Name == "" {
			http.Error(w, "Stock name is required", http.StatusBadRequest)
			return
		}

		// Simpan 'stock' (struct) ke context
		ctx := context.WithValue(r.Context(), stockBodyKey, stock)

		// Lanjutkan ke handler/middleware berikutnya
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ValidateStockForm(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// 1. Parse data form dari request
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		// 2. Ambil nilai dari form, BUKAN dari JSON
		// 'name', 'stock_code' harus sama dengan atribut 'name' di <input> HTML Anda
		var stock models.Stock
		// Ambil nilai name
		stock.Name = r.FormValue("name")
		// Ambil string dari form untuk quantity dan konversi ke int (input name harus "quantity")
		quantityStr := r.FormValue("quantity")
		if quantityStr != "" {
			qty, err := strconv.Atoi(quantityStr)
			if err != nil {
				http.Error(w, "Invalid quantity", http.StatusBadRequest)
				return
			}
			stock.Quantity = qty
		}
		// (Anda mungkin perlu konversi tipe data jika ada angka, dll)
		// (Anda mungkin perlu konversi tipe data jika ada angka, dll)

		// (Opsional) Validasi data di sini
		if stock.Name == "" {
			http.Error(w, "Stock name is required", http.StatusBadRequest)
			return
		}

		// 3. Simpan 'stock' (struct) ke context
		ctx := context.WithValue(r.Context(), stockBodyKey, stock)

		// Lanjutkan ke handler/middleware berikutnya
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ValidateStockFormPartial(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		var stock models.Stock
		stock.Name = r.FormValue("name") // Ambil nama (bisa "")

		// Ambil quantity (sesuai form Anda: "quantity" lowercase)
		quantityStr := r.FormValue("quantity")

		// Hanya proses quantity jika diisi
		if quantityStr != "" {
			quantity, err := strconv.Atoi(quantityStr)
			if err != nil {
				http.Error(w, "Quantity must be a valid number", http.StatusBadRequest)
				return
			}
			if quantity <= 0 {
				// Kita anggap 0 atau negatif tidak valid JIKA diisi
				http.Error(w, "Quantity must be greater than 0", http.StatusBadRequest)
				return
			}
			stock.Quantity = quantity
		}

		// Validasi "Boleh kosong salah satu"
		if stock.Name == "" && stock.Quantity == 0 {
			// Cek di service kamu, UpdateStock() sudah menangani ErrNoFields.
			// Tapi lebih baik handle di sini.
			http.Error(w, "At least one field (Name or Quantity) is required to update", http.StatusBadRequest)
			return
		}

		// Simpan data parsial ke context
		ctx := context.WithValue(r.Context(), stockBodyKey, stock)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ValidateUserBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user models.User

		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), userBodyKey, user)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AuthMiddleware(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenString string
			// 1. Ambil token dari header Authorization (Kode Anda sudah benar)
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
				if tokenString == authHeader {
					http.Error(w, "Invalid token format", http.StatusUnauthorized)
					return
				}
			} else {
				// --- TAMBAHAN UNTUK HTMX ---
				// 2. Jika tidak ada header, coba ambil dari Cookie (Untuk Web/HTMX)
				// "jwt-token" adalah nama cookie yang Anda atur saat login versi web
				cookie, err := r.Cookie("jwt-token")
				if err == nil {
					// Cookie ditemukan, gunakan nilainya
					tokenString = cookie.Value
				}
				// --- AKHIR TAMBAHAN ---
			}

            if tokenString == "" {
                if r.Header.Get("HX-Request") == "true" {
                    w.Header().Set("HX-Redirect", "/login")
                    http.Error(w, "Unauthorized (redirecting)", http.StatusUnauthorized)
                    return
                }

                http.Redirect(w, r, "/login", http.StatusSeeOther)
                return
            }

			// 2. Parse dan Validasi Token (Kode Anda sudah benar)
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return jwtSecret, nil
			})

			// 3. Tangani Error (Kode Anda sudah benar)
			if err != nil {
				if errors.Is(err, jwt.ErrTokenExpired) {
					http.Error(w, "Token is expired", http.StatusUnauthorized)
				} else {
					log.Printf("Invalid token: %v", err)
					http.Error(w, "Invalid token", http.StatusUnauthorized)
				}
				return
			}

			// 4. Cek token valid dan simpan claims (INI YANG DIPERBAIKI)
			if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {

				// AMBIL 'sub' SEBAGAI STRING
				idStr, ok := claims["sub"].(string)
				if !ok {
					http.Error(w, "Invalid token claims: 'sub' is not a string", http.StatusUnauthorized)
					return
				}

				// PARSE STRING KE UUID
				userID, err := uuid.Parse(idStr)
				if err != nil {
					http.Error(w, "Invalid token claims: 'sub' is not a valid UUID", http.StatusUnauthorized)
					return
				}

				// SIMPAN 'userID' (tipe uuid.UUID) KE CONTEXT
				ctx := context.WithValue(r.Context(), userContextKey, userID)
				next.ServeHTTP(w, r.WithContext(ctx))
			} else {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
		})
	}
}

func RedirectIfAuthenticated(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Coba ambil cookie
			cookie, err := r.Cookie("jwt-token")
			if err != nil {
				// Tidak ada cookie, user belum auth.
				// Lanjutkan ke handler (tampilkan halaman login)
				next.ServeHTTP(w, r)
				return
			}

			// 2. Cookie ada, coba validasi
			tokenString := cookie.Value
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return jwtSecret, nil
			})

			// 3. Cek validitas
			if err == nil && token.Valid {
				// Token VALID. Jangan tunjukkan login, lempar ke dashboard
				http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
				return
			}

			// Token TIDAK VALID (kadaluwarsa, dll)
			// (Opsional) Hapus cookie yang buruk
			http.SetCookie(w, &http.Cookie{
				Name: "jwt-token", Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
			})
			// Lanjutkan ke handler (tampilkan halaman login)
			next.ServeHTTP(w, r)
		})
	}
}

// --- Helper Functions ---
// Fungsi ini akan dipakai oleh handler untuk mengambil data dari context

func GetStockIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(stockIDKey).(uuid.UUID)
	return id, ok
}

func GetStockFromContext(ctx context.Context) (models.Stock, bool) {
	stock, ok := ctx.Value(stockBodyKey).(models.Stock)
	return stock, ok
}

func GetUserFromContext(ctx context.Context) (models.User, bool) {
	user, ok := ctx.Value(userBodyKey).(models.User)
	return user, ok
}

func GetUserClaimsFromContext(ctx context.Context) (jwt.MapClaims, bool) {
	claims, ok := ctx.Value(userClaimsKey).(jwt.MapClaims)
	return claims, ok
}

func GetUserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userContextKey).(uuid.UUID)
	return id, ok
}
