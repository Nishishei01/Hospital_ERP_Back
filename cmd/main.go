package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Nishishei01/Hospital_ERP_Back/internal/config"
	handler "github.com/Nishishei01/Hospital_ERP_Back/internal/handler"
	"github.com/Nishishei01/Hospital_ERP_Back/internal/services"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	config.LoadEnv()

	ctx := context.Background()
	connStr := config.DbUrl()

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatalf("Unable to parse database: %v", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("Unable to create connection pool: %v", err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	log.Println("Database connected successfully via pgxpool!")

	// 1. ตรวจสอบและสร้างตาราง documents หากไม่มีอยู่ในฐานข้อมูล
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS documents (
			id SERIAL PRIMARY KEY,
			entity_type VARCHAR(50) NOT NULL,
			document_id VARCHAR(50) UNIQUE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP WITH TIME ZONE
		);
	`)
	if err != nil {
		log.Fatalf("Unable to initialize database schema: %v", err)
	}
	log.Println("Database schema checked/initialized.")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. เมาท์ Service และ Handler เข้ากับ Mux
	svc := services.NewDocumentService(pool)
	dh := handler.NewDocumentHandler(svc)
	mux := handler.SetupRoutes(dh)

	fmt.Printf("Starting server at port :%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
