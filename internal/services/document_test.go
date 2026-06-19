package services

import (
	"context"
	"sync"
	"testing"

	"github.com/Nishishei01/Hospital_ERP_Back/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestTable(t *testing.T, pool *pgxpool.Pool) {
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		DROP TABLE IF EXISTS documents;
		CREATE TABLE documents (
			id SERIAL PRIMARY KEY,
			entity_type VARCHAR(50) NOT NULL,
			document_id VARCHAR(50) UNIQUE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP WITH TIME ZONE
		);
	`)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}
}

func TestIssueCode_Concurrency(t *testing.T) {
	config.LoadEnv()
	ctx := context.Background()

	dbUrl := config.DbUrl()
	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		t.Fatalf("Failed to connect to db: %v", err)
	}
	defer pool.Close()

	setupTestTable(t, pool)

	svc := NewDocumentService(pool)

	numRequests := 50
	var wg sync.WaitGroup
	codesChan := make(chan string, numRequests)
	errChan := make(chan error, numRequests)

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, err := svc.IssueCode(ctx, "test_order")
			if err != nil {
				errChan <- err
			} else {
				codesChan <- code
			}
		}()
	}

	wg.Wait()
	close(codesChan)
	close(errChan)

	if len(errChan) > 0 {
		t.Fatalf("พบข้อผิดพลาดขณะทำงาน Concurrent: %v", <-errChan)
	}

	codeMap := make(map[string]bool)
	for code := range codesChan {
		if codeMap[code] {
			t.Fatalf("❌ FAIL: พบรหัสซ้ำในระบบ: %s", code)
		}
		codeMap[code] = true
	}

	t.Logf("✅ Success! สร้างรหัสไม่ซ้ำกันจำนวน %d รหัสแบบ Concurrent สำเร็จ", numRequests)
}
