package service

import (
	"database/sql"
	"errors"
	"log"
	"os"
	models "stockoverview/API/Models"
	repository "stockoverview/API/Repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound    = errors.New("user with this email not found")
	ErrInvalidPassword = errors.New("invalid password")
	ErrUserExists      = errors.New("user with this email already exists")
	ErrStockExists     = errors.New("stock with this name already exists")
	ErrStockNotFound   = errors.New("stock not found")
	ErrNoFields        = errors.New("no fields to update")
)

var JwtToken string = os.Getenv("JWT_TOKEN")

type StockService interface {
	CreateUser(user models.User) (uuid.UUID, error) // <-- UBAH RETURN
	LoginService(user models.User) (string, error)
	CreateStock(stock models.Stock, userID uuid.UUID) (models.Stock, error) // <-- UBAH
	GetStockByID(id uuid.UUID) (models.Stock, error)                        // <-- UBAH
	GetAllStocks(userID uuid.UUID) ([]models.Stock, error)                  // <-- UBAH
	UpdateStock(id uuid.UUID, stock models.Stock) (models.Stock, error)     // <-- UBAH
	DeleteStock(id uuid.UUID) error                                         // <-- UBAH
}

type StockServiceImpl struct {
	repo      repository.StockRepository
	jwtSecret []byte
}

func NewStockService(repo repository.StockRepository, jwtSecret []byte) StockService {
	return &StockServiceImpl{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *StockServiceImpl) CreateUser(user models.User) (uuid.UUID, error) {
	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		log.Printf("error encrypting password : %v", err)
		return uuid.Nil, err
	}

	user.Password = string(encryptedPassword)

	newID, err := s.repo.CreateUser(user)
	if err != nil {
		log.Printf("error creating user : %v", err)
		return uuid.Nil, err
	}
	return newID, nil
}

func (s *StockServiceImpl) LoginService(user models.User) (string, error) {
	// 1. Dapatkan user dari database berdasarkan email
	var existUser models.User
	var err error

	if user.Username != "" {
		existUser, err = s.repo.GetUserByUsername(user.Username)
	} else if user.Email != "" {
		existUser, err = s.repo.GetUserByEmail(user.Email)
	} else {
		return "", ErrUserNotFound
	}

	if err != nil {
		// 2. Tangani error 'User Tidak Ditemukan' secara spesifik
		if err == sql.ErrNoRows {
			return "", ErrUserNotFound
		}
		// Tangani error database lainnya
		log.Printf("error getting user by email : %v", err)
		return "", err
	}

	// 3. Bandingkan hash password dari DB dengan password dari payload
	err = bcrypt.CompareHashAndPassword([]byte(existUser.Password), []byte(user.Password))
	if err != nil {
		// 4. Jika password salah, kembalikan error bisnis yang jelas
		return "", ErrInvalidPassword
	}

	// 5. Password cocok, buat token JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      existUser.ID, // Praktik yang baik untuk menyertakan ID
		"username": existUser.Username,
		"exp":      time.Now().Add(time.Minute * 30).Unix(),
	})

	// 6. Tanda tangani token dengan secret key dari struct
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		log.Printf("Error signing token: %v", err)
		return "", err
	}

	// 7. Kembalikan token
	return tokenString, nil
}

func (s *StockServiceImpl) CreateStock(stock models.Stock, userID uuid.UUID) (models.Stock, error) {
	_, err := s.repo.GetStockByName(stock.Name)
	if err == nil {
		return models.Stock{}, ErrStockExists
	} else if err != sql.ErrNoRows {
		log.Printf("error checking exisiting error = %v", err)
		return models.Stock{}, err
	}

	stock.AddedAt = time.Now()
	stock.UserID = userID

	newID, err := s.repo.CreateStock(stock)

	if err != nil {
		log.Printf("Error inserting new stock = %v", err)
		return models.Stock{}, err
	}

	stock.ID = newID

	return stock, nil
}

// (Di dalam service/stock_service.go, di bawah fungsi lain)

func (s *StockServiceImpl) GetStockByID(id uuid.UUID) (models.Stock, error) {
	// Repository currently exposes GetStockById(id uuid.UUID) without user filtering.
	// If you prefer repository-level ownership enforcement, add GetStockByIdAndUser in the repo.
	stock, err := s.repo.GetStockById(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Stock{}, ErrStockNotFound
		}
		log.Printf("error getting stock by id: %v", err)
		return models.Stock{}, err
	}

	return stock, nil
}

func (s *StockServiceImpl) GetAllStocks(userID uuid.UUID) ([]models.Stock, error) {
	row, err := s.repo.GetAllStocks(userID)
	if err != nil {
		log.Printf("error retrieving stock : %v", err)
		return nil, err
	}
	return row, err
}

func (s *StockServiceImpl) UpdateStock(id uuid.UUID, stock models.Stock) (models.Stock, error) {
	if stock.Name == "" && stock.Quantity == 0 {
		return models.Stock{}, ErrNoFields
	}

	updated, err := s.repo.UpdateStock(id, stock)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Stock{}, err
		}
		log.Printf("Error updating stock: %v", err)
		return models.Stock{}, err
	}
	return updated, nil
}

func (s *StockServiceImpl) DeleteStock(id uuid.UUID) error {
	rowsAffected, err := s.repo.DeleteStock(id)
	if err != nil {
		log.Printf("Error deleting stock : %v", err)
		return err
	}
	if rowsAffected == 0 {
		return ErrStockNotFound
	}
	return nil
}
