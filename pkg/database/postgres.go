package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/vhgomes/wallet-go/pkg/logging"
)

type PostgresDB struct {
	*sql.DB
}

func NewPostgresDB(dbType, dbName, dbUser, dbPass, dbHost, dbPort string) (*PostgresDB, error) {
	logging.Info("Inicializing PostgresDB")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPass, dbName,
	)

	db, err := sql.Open(dbType, connStr)
	if err != nil {
		logging.Error("Failed to open PostgreSQL connection", err)
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		logging.Error("Failed to connect to PostgreSQL", err)
		return nil, err
	}

	logging.Info("Connected to PostgreSQL")
	return &PostgresDB{db}, nil
}
