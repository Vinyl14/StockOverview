package repository

import (
	"fmt"
	models "stockoverview/API/Models"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type StockRepository interface {
	CreateStock(stock models.Stock) (uuid.UUID, error)
	GetUserByEmail(email string) (models.User, error)
	GetUserByUsername(username string) (models.User, error)
	CreateUser(user models.User) (uuid.UUID, error)
	GetStockByName(name string) (models.Stock, error)
	GetStockById(id uuid.UUID) (models.Stock, error)
	GetAllStocks(userID uuid.UUID) ([]models.Stock, error)
	UpdateStock(id uuid.UUID, stock models.Stock) (models.Stock, error)
	DeleteStock(id uuid.UUID) (int64, error)
}

type sqlxStockRepository struct {
	DB *sqlx.DB
}

func NewStockRepository(db *sqlx.DB) StockRepository {
	return &sqlxStockRepository{DB: db}
}

func (r *sqlxStockRepository) GetUserByEmail(email string) (models.User, error) {
	var user models.User

	err := r.DB.Get(&user, `SELECT id, username, email, password FROM users WHERE email = $1`, email)
	return user, err
}

func (r *sqlxStockRepository) GetUserByUsername(username string) (models.User, error) {
	var user models.User

	err := r.DB.Get(&user, `SELECT id, username, email, password FROM users WHERE username = $1`, username)
	return user, err
}

func (r *sqlxStockRepository) CreateUser(user models.User) (uuid.UUID, error) {
	query := `INSERT INTO users (username, email, password) VALUES (:username, :email, :password) RETURNING id`

	rows, err := r.DB.NamedQuery(query, user)

	if err != nil {
		return uuid.Nil, err
	}

	var newID uuid.UUID

	if rows.Next() {
		rows.Scan(&newID)
	}
	return newID, nil
}

func (r *sqlxStockRepository) CreateStock(stock models.Stock) (uuid.UUID, error) {
	query := `INSERT INTO stocks (name, quantity, added_at, user_id) 
               VALUES (:name, :quantity, :added_at, :user_id) 
               RETURNING id`

	rows, err := r.DB.NamedQuery(query, stock)

	if err != nil {
		return uuid.Nil, err
	}

	var newID uuid.UUID

	if rows.Next() {
		rows.Scan(&newID)
	}

	return newID, nil

}

func (r *sqlxStockRepository) GetAllStocks(userID uuid.UUID) ([]models.Stock, error) {
	var stocks []models.Stock
	err := r.DB.Select(&stocks, `SELECT id, name, quantity, added_at FROM stocks WHERE user_id = $1`, userID)
	return stocks, err
}

func (r *sqlxStockRepository) GetStockByName(name string) (models.Stock, error) {
	var stock models.Stock

	err := r.DB.Get(&stock, `SELECT id, name, quantity, added_at FROM stocks WHERE name = $1`, name)
	return stock, err
}

func (r *sqlxStockRepository) GetStockById(id uuid.UUID) (models.Stock, error) {
	var stock models.Stock

	err := r.DB.Get(&stock, `SELECT id, name, quantity, added_at FROM stocks WHERE id = $1`, id)
	return stock, err
}

func (r *sqlxStockRepository) DeleteStock(id uuid.UUID) (int64, error) {
	result, err := r.DB.Exec(`DELETE FROM stocks WHERE id = $1`, id)

	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (r *sqlxStockRepository) UpdateStock(id uuid.UUID, stock models.Stock) (models.Stock, error) {

	args := []interface{}{}
	setClauses := []string{}
	paramCount := 1

	if stock.Name != "" {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", paramCount))
		args = append(args, stock.Name)
		paramCount++
	}

	if stock.Quantity != 0 {
		setClauses = append(setClauses, fmt.Sprintf("quantity = $%d", paramCount))
		args = append(args, stock.Quantity)
		paramCount++
	}

	if len(setClauses) == 0 {
		return r.GetStockById(id)
	}

	query := "UPDATE stocks SET " + strings.Join(setClauses, ", ")
	query += fmt.Sprintf(" WHERE id = $%d", paramCount)

	query += " RETURNING id, name, quantity, added_at"
	args = append(args, id)

	var resultStock models.Stock
	err := r.DB.QueryRowx(query, args...).StructScan(&resultStock)
	return resultStock, err
}
