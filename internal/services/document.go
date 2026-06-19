package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/Nishishei01/Hospital_ERP_Back/internal/domains"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DocumentService struct {
	db *pgxpool.Pool
}

func NewDocumentService(db *pgxpool.Pool) *DocumentService {
	return &DocumentService{db: db}
}

func getPrefix(entityType string) string {
	switch entityType {
	case "work_order":
		return "WO"
	case "contract":
		return "CT"
	case "issue_note":
		return "ISS"
	default:
		return "DOC"
	}
}

func (s *DocumentService) IssueCode(ctx context.Context, entityType string) (string, error) {
	prefix := getPrefix(entityType)
	year := time.Now().Year() + 543
	prefixWithYear := fmt.Sprintf("%s-%d", prefix, year)

	maxRetries := 100
	for attempt := 0; attempt < maxRetries; attempt++ {
		var currentMax string

		queryMax := `
			SELECT document_id 
			FROM documents 
			WHERE document_id LIKE $1 
			ORDER BY document_id DESC 
			LIMIT 1
		`
		err := s.db.QueryRow(ctx, queryMax, prefixWithYear+"-%").Scan(&currentMax)

		nextNum := 1
		if err == nil {
			parts := strings.Split(currentMax, "-")
			if len(parts) == 3 {
				fmt.Sscanf(parts[2], "%d", &nextNum)
				nextNum++
			}
		}

		newCode := fmt.Sprintf("%s-%04d", prefixWithYear, nextNum)

		insertQuery := `
			INSERT INTO documents (entity_type, document_id) 
			VALUES ($1, $2)
		`
		_, err = s.db.Exec(ctx, insertQuery, entityType, newCode)
		if err == nil {
			return newCode, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
			continue
		}
		return "", err
	}

	return "", errors.New("failed to issue unique code due to high contention")
}

// limit + offset filter entity, search doc id softdelete
func (s *DocumentService) GetAll(ctx context.Context, search string, entity string, limit int, offset int) ([]domains.Document, error) {
	query := `
		SELECT id, document_id, entity_type, created_at 
		FROM documents 
		WHERE deleted_at IS NULL
		`
	if search != "" {
		query += fmt.Sprintf(" AND document_id LIKE '%%%s%%'", search)
	}
	if entity != "" {
		query += fmt.Sprintf(" AND entity_type = '%s'", entity)
	}
	query += fmt.Sprintf(" ORDER BY id DESC LIMIT %d OFFSET %d", limit, offset)

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var documents []domains.Document
	for rows.Next() {
		var doc domains.Document
		if err := rows.Scan(&doc.ID, &doc.DocumentID, &doc.EntityType, &doc.CreatedAt); err != nil {
			return nil, err
		}
		documents = append(documents, doc)
	}

	return documents, nil
}
