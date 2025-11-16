package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	// "reflect" // <-- Dihapus, tidak perlu

	models "stockoverview/API/Models"
	service "stockoverview/API/Service"
	middleware "stockoverview/API/middleware"
)

// Kita butuh struct untuk menampung template yang sudah di-parse
type WebHandler struct {
	stockService service.StockService
	templates    *template.Template
}

// Buat constructor baru untuk WebHandler
func NewWebHandler(s service.StockService) *WebHandler {
	// Parse semua template kita saat aplikasi start
	// Pastikan path-nya benar
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatalf("Error parsing templates: %v", err)
	}

	return &WebHandler{
		stockService: s,
		templates:    tmpl,
	}
}

// Handler untuk menyajikan halaman utama (Shell)
func (h *WebHandler) HandleShowDashboard(w http.ResponseWriter, r *http.Request) {
	// Eksekusi template "dashboard.html"
	err := h.templates.ExecuteTemplate(w, "dashboard.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Handler untuk HTMX (Fragment)
func (h *WebHandler) HandleGetStockList(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menjalankan HandleGetStockList ---")

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Println("Error: tidak bisa mendapatkan userID dari context di HandleGetStockList")
		http.Error(w, "User not authenticated (context error)", http.StatusUnauthorized)
		return
	}

	stocks, err := h.stockService.GetAllStocks(userID) // <-- Sesuai service
	if err != nil {
		log.Printf("Error memanggil GetAllStocks untuk user %s: %v", userID, err)
		http.Error(w, "Gagal mengambil data stok", http.StatusInternalServerError)
		return
	}

	log.Printf("Sukses mengambil data, %d stok ditemukan untuk user %s", len(stocks), userID)
	err = h.templates.ExecuteTemplate(w, "stock-list.html", stocks)
	if err != nil {
		log.Printf("Error execute template 'stock-list.html': %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// (Asumsi Anda punya template 'login.html')
func (h *WebHandler) HandleShowLoginPage(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "login.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Handler untuk memproses login DARI FORM
func (h *WebHandler) HandleWebLogin(w http.ResponseWriter, r *http.Request) {
	log.Println("Menerima request login web...")

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" {
		http.Error(w, "Username dan password harus diisi", http.StatusBadRequest)
		return
	}

	user := models.User{
		Username: username,
		Password: password,
	}
	tokenString, err := h.stockService.LoginService(user) // <-- Sesuai service
	if err != nil {
		log.Printf("Login gagal untuk %s: %v", username, err)
		http.Error(w, "Username atau password salah", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt-token",
		Value:    tokenString,
		Path:     "/",
		HttpOnly: true,
	})

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// Handler untuk menyajikan form penambahan stok (fragment)
func (h *WebHandler) HandleShowAddStockForm(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menjalankan HandleShowAddStockForm ---")
	err := h.templates.ExecuteTemplate(w, "add-stock-form.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Handler untuk memproses penambahan stok dari FORM
func (h *WebHandler) HandleAddStockWeb(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menerima HandleAddStockWeb ---")

	// 1. Ambil userID (Blok 'reflect' yang membingungkan DIHAPUS)
	userUUID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Println("Error: userID tidak ditemukan di context untuk HandleAddStockWeb")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Ambil data stok dari context
	stock, ok := middleware.GetStockFromContext(r.Context())
	if !ok {
		log.Println("Error: stock data tidak ditemukan di context setelah ValidateStockForm")
		http.Error(w, "Invalid stock data", http.StatusBadRequest)
		return
	}

	// Assign userID ke stok sebelum disimpan
	stock.UserID = userUUID

	// 3. Panggil service (Sudah sesuai)
	_, err := h.stockService.CreateStock(stock, userUUID) // <-- Sesuai service
	if err != nil {
		log.Printf("Error menambah stok: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`<div id="add-stock-message" class="mb-4 text-red-500 text-sm">Gagal menambah stok: %v</div>`, err)))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`<div id="add-stock-message" class="mb-4 text-green-600 text-sm">Stok berhasil ditambahkan!</div>`))
}

// Handler untuk Logout
func (h *WebHandler) HandleWebLogout(w http.ResponseWriter, r *http.Request) {
    // Hapus cookie
    http.SetCookie(w, &http.Cookie{
        Name:     "jwt-token",
        Value:    "",
        Path:     "/",
        HttpOnly: true,
        MaxAge:   -1,
    })

    // Kalau request datang dari HTMX
    if r.Header.Get("HX-Request") == "true" {
        w.Header().Set("HX-Redirect", "/login")
        w.WriteHeader(http.StatusOK)
        return
    }

    // Kalau request biasa (non-HTMX)
    http.Redirect(w, r, "/login", http.StatusSeeOther)
}


// HandleShowEditStockForm menyajikan form edit yang sudah diisi data
func (h *WebHandler) HandleShowEditStockForm(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menjalankan HandleShowEditStockForm ---")

	// 1. Ambil stockID dari context (sudah di-parse oleh middleware ParseStockID)
	stockID, ok := middleware.GetStockIDFromContext(r.Context())
	if !ok {
		log.Println("Error: stockID tidak ditemukan di context")
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}

	// 3. Panggil service untuk mengambil detail stok
	// PENTING: Ini memanggil GetStockByID, yang harus kamu tambahkan ke service
	stock, err := h.stockService.GetStockByID(stockID)
	if err != nil {
		log.Printf("Error GetStockByID: %v", err)
		http.Error(w, "Stock not found or you do not have permission", http.StatusNotFound)
		return
	}

	// 4. Render template 'edit-stock-form.html' baru dengan data stok
	err = h.templates.ExecuteTemplate(w, "edit-stock-form.html", stock)
	if err != nil {
		log.Printf("Error execute template 'edit-stock-form.html': %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleUpdateStockWeb memproses update stok dari form
func (h *WebHandler) HandleUpdateStockWeb(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menerima HandleUpdateStockWeb ---")

	stockID, ok := middleware.GetStockIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}

	// (UserID tidak terpakai oleh service Anda saat ini, tapi kita tetap ambil)
	_, ok = middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	stockData, ok := middleware.GetStockFromContext(r.Context())
	if !ok {
		http.Error(w, "Invalid stock data", http.StatusBadRequest)
		return
	}

	// Panggil service (PERBAIKAN DI SINI)
	// Signature service: UpdateStock(id uuid.UUID, stock models.Stock)
	_, err := h.stockService.UpdateStock(stockID, stockData) // <-- DISESUAIKAN
	if err != nil {
		log.Printf("Error update stok: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`<div id="add-stock-message" class="mb-4 text-red-500 text-sm">Gagal update stok: %v</div>`, err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`<div id="add-stock-message" class="mb-4 text-green-600 text-sm">Stok berhasil di-update!</div>`))
}

// HandleDeleteStockWeb menangani penghapusan stok
func (h *WebHandler) HandleDeleteStockWeb(w http.ResponseWriter, r *http.Request) {
	log.Println("--- DEBUG: Menerima HandleDeleteStockWeb ---")

	stockID, ok := middleware.GetStockIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}

	// (UserID tidak terpakai oleh service Anda saat ini, tapi kita tetap ambil)
	_, ok = middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Panggil service (PERBAIKAN DI SINI)
	// Signature service: DeleteStock(id uuid.UUID)
	err := h.stockService.DeleteStock(stockID) // <-- DISESUAIKAN
	if err != nil {
		log.Printf("Error delete stok: %v", err)
		http.Error(w, "Gagal menghapus stok", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(nil)
}
