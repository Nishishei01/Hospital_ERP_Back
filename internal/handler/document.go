package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/Nishishei01/Hospital_ERP_Back/internal/domains"
	"github.com/Nishishei01/Hospital_ERP_Back/internal/llm"
	"github.com/Nishishei01/Hospital_ERP_Back/internal/services"
)

type DocumentHandler struct {
	serv *services.DocumentService
}

func NewDocumentHandler(serv *services.DocumentService) *DocumentHandler {
	return &DocumentHandler{serv: serv}
}

func (h *DocumentHandler) HandleClassify(w http.ResponseWriter, r *http.Request) {
	var req domains.ClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	entityType := llm.AnalyzeDocument(req.Text)

	docID, err := h.serv.IssueCode(r.Context(), entityType)
	if err != nil {
		log.Println("Database error in IssueCode:", err)
		http.Error(w, "เกิดข้อผิดพลาดในการบันทึกเอกสารลงฐานข้อมูล", http.StatusInternalServerError)
		return
	}

	var typeLabel string
	switch entityType {
	case "work_order":
		typeLabel = "ใบแจ้งซ่อม (Work Order)"
	case "contract":
		typeLabel = "สัญญาผู้ขาย (Contract)"
	case "issue_note":
		typeLabel = "ใบเบิกพัสดุ (Issue Note)"
	default:
		typeLabel = "เอกสารทั่วไป (General Document)"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	resp := domains.ClassifyResponse{
		Message:    fmt.Sprintf("บันทึกสำเร็จ รหัสเอกสาร: %s | ประเภท: %s", docID, typeLabel),
		DocumentID: docID,
		EntityType: entityType,
	}
	json.NewEncoder(w).Encode(resp)
}

func (h *DocumentHandler) HandleGetAllClassify(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	entity := r.URL.Query().Get("entity")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if p, err := strconv.Atoi(pageStr); err == nil {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil {
		limit = l
	}

	offset := (page - 1) * limit

	result, err := h.serv.GetAll(r.Context(), search, entity, limit, offset)
	if err != nil {
		http.Error(w, "Failed to get documents", http.StatusInternalServerError)
		return
	}

	if result == nil {
		result = []domains.Document{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
