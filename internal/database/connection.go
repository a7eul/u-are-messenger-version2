package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Auth    *pgxpool.Pool
	User    *pgxpool.Pool
	Chat    *pgxpool.Pool
	Message *pgxpool.Pool
	File    *pgxpool.Pool
	Email   *pgxpool.Pool
}

func NewDB() *DB {
	db := &DB{}

	db.Auth = connectDB("AUTH_DB_URL")
	db.User = connectDB("USER_DB_URL")
	db.Chat = connectDB("CHAT_DB_URL")
	db.Message = connectDB("MESSAGE_DB_URL")
	db.File = connectDB("FILE_DB_URL")
	db.Email = connectDB("EMAIL_DB_URL")

	return db
}

func connectDB(envVar string) *pgxpool.Pool {
	url := os.Getenv(envVar)
	if url == "" {
		log.Fatalf("Переменная %s не установлена", envVar)
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatalf("Не удалось подключиться к %s: %v", envVar, err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Не удалось пингануть %s: %v", envVar, err)
	}

	fmt.Printf("Подключено к %s\n", envVar)
	return pool
}

func (db *DB) Close() {
	db.Auth.Close()
	db.User.Close()
	db.Chat.Close()
	db.Message.Close()
	db.File.Close()
	db.Email.Close()
}