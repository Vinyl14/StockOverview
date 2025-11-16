package main

import (
	"log"
	"net/http"
	"os"
	handler "stockoverview/API/Handler"
	repository "stockoverview/API/Repository"
	service "stockoverview/API/Service"
	"stockoverview/API/middleware"
	"stockoverview/database"

	"github.com/joho/godotenv"
)

func main() {
	// --- 1. Setup ---
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	jwtSecret := os.Getenv("JWT_TOKEN")
	if jwtSecret == "" {
		log.Fatal("JWT_TOKEN environment variable not set!")
	}
	jwtSecretBytes := []byte(jwtSecret)

	// Asumsi: 'authCheck' adalah middleware hybrid (Header + Cookie) yang baru Anda buat
	authCheck := middleware.AuthMiddleware(jwtSecretBytes)

	database.RunMigrations()

	db, err := database.ConnectDb()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	// --- 2. Dependencies (Repo, Service, Handlers) ---
	stockRepo := repository.NewStockRepository(db)
	stockService := service.NewStockService(stockRepo, jwtSecretBytes)

	apiHandler := handler.NewStockHandler(stockService)
	webHandler := handler.NewWebHandler(stockService) // Handler HTMX Anda

	// --- 3. Wiring Middleware (API) ---
	loginHandler := middleware.ValidateUserBody(http.HandlerFunc(apiHandler.Login))
	registerHandler := middleware.ValidateUserBody(http.HandlerFunc(apiHandler.AddUser))
	validateTokenHandler := authCheck(http.HandlerFunc(apiHandler.ValidateToken))
	addStockHandler := authCheck(middleware.ValidateStockBody(http.HandlerFunc(apiHandler.AddStock)))
	updateStockHandler := authCheck(middleware.ParseStockID(middleware.ValidateStockBody(http.HandlerFunc(apiHandler.UpdateStock))))
	deleteStockHandler := authCheck(middleware.ParseStockID(http.HandlerFunc(apiHandler.DeleteStock)))

	// (Perbaikan) Sebaiknya 'ViewStock' (API) juga diproteksi
	viewStockApiHandler := authCheck(http.HandlerFunc(apiHandler.ViewStock))

	// --- 4. Wiring Middleware (Web/HTMX) ---
	// (PENTING) Rute web Anda juga harus diproteksi dengan 'authCheck'
	showDashboardHandler := authCheck(http.HandlerFunc(webHandler.HandleShowDashboard))
	getWebStocksHandler := authCheck(http.HandlerFunc(webHandler.HandleGetStockList))
    // Handler untuk menampilkan form add stock (dilindungi auth)
    showAddStockFormHandler := authCheck(http.HandlerFunc(webHandler.HandleShowAddStockForm))
    
    // Handler untuk memproses add stock (dilindungi auth dan validasi form)
    addStockWebHandler := authCheck(middleware.ValidateStockForm(http.HandlerFunc(webHandler.HandleAddStockWeb)))
    showEditStockFormHandler := authCheck(middleware.ParseStockID(http.HandlerFunc(webHandler.HandleShowEditStockForm)))
    updateStockWebHandler := authCheck(middleware.ParseStockID(middleware.ValidateStockForm(http.HandlerFunc(webHandler.HandleUpdateStockWeb))))
    
    // --- HANDLER BARU UNTUK DELETE ---
    // Rute: DELETE /web/stocks/delete/{id}
    // Middleware: Auth (cek login) -> ParseStockID (ambil {id})
    deleteStockWebHandler := authCheck(middleware.ParseStockID(http.HandlerFunc(webHandler.HandleDeleteStockWeb)))
    
    // Handler untuk Logout
    webLogoutHandler := http.HandlerFunc(webHandler.HandleWebLogout)

	// --- 5. Inisialisasi Mux (HARUS DI SINI) ---
	app := http.NewServeMux()

	// --- 6. Pendaftaran Rute ---

	// === Rute API (JSON) ===
	// Rute Publik (API)
	app.Handle("POST /api/login", loginHandler)
	app.Handle("POST /api/register", registerHandler)

	// Rute Terlindungi (API)
	app.Handle("POST /api/stocks", addStockHandler)
	app.Handle("GET /api/stocks/validate", validateTokenHandler)
	app.Handle("POST /api/stocks/update/{id}", updateStockHandler)
	app.Handle("DELETE /api/stocks/delete/{id}", deleteStockHandler)
	app.Handle("GET /api/stocks/list", viewStockApiHandler) // <-- Sudah diproteksi

	// === Rute WEB (HTMX / HTML) ===
	// Rute Terlindungi (Web)
	app.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	// BUNGKUS HANDLER LOGIN DENGAN MIDDLEWARE BARU
	redirectIfAuthenticated := middleware.RedirectIfAuthenticated(jwtSecretBytes)
	showLoginPageHandler := redirectIfAuthenticated(http.HandlerFunc(webHandler.HandleShowLoginPage))
	app.Handle("GET /login", showLoginPageHandler) // <-- GUNAKAN HANDLER YANG SUDAH DIBUNGKUS
	app.HandleFunc("POST /web/login", webHandler.HandleWebLogin)
	app.Handle("GET /dashboard", showDashboardHandler) // <-- Ini menyajikan halaman utama
	app.Handle("GET /web/stocks", getWebStocksHandler) // <-- Ini menyajikan fragment HTMX
    app.Handle("GET /web/stocks/add-form", showAddStockFormHandler) // Untuk memuat form pop-up
    app.Handle("GET /web/stocks/edit-form/{id}", showEditStockFormHandler)
    app.Handle("POST /web/stocks/update/{id}", updateStockWebHandler) // Untuk memproses update stock
    app.Handle("POST /web/stocks/delete/{id}", deleteStockWebHandler) // Untuk memproses delete stock
    app.Handle("POST /web/stocks", addStockWebHandler) // Untuk memproses add stock
    
    app.Handle("POST /web/logout", webLogoutHandler)

	// TODO: Anda perlu rute "POST /web/login" di sini yang mengatur cookie
	// app.Handle("POST /web/login", webLoginHandler)

	// --- 7. Start Server ---
	log.Println("Starting server on :4000")
	if errs := http.ListenAndServe(":4000", app); errs != nil {
		log.Fatalf("Server failed to start: %v", errs)
	}
}
