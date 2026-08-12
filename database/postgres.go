package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

const (
  host     = "localhost"
  port     = 5432
  user     = "postgres"
  password = "admin123"
  dbname   = "tsg_chat"
)

func Connect() (*sql.DB, error) {
	fmt.Println("Starting database connection")
  	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
    	"password=%s dbname=%s sslmode=disable",
    	host, port, user, password, dbname)
  
  	db, err := sql.Open("postgres", psqlInfo)
  	if err != nil {
    	return nil, err
  	}

  	if err := db.Ping(); err != nil {
    	db.Close()
		return nil, err
  	}

  	fmt.Println("Successfully connected!")

  	return db, nil
}