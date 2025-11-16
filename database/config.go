package database

import (
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func ConnectDb() (*sqlx.DB, error) {
	var credential string = os.Getenv("DATABASE_URL")
	db, err := sqlx.Connect("postgres", credential)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Berhasil terhubung ke database!")

	return db, nil
}	
