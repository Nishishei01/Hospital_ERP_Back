package handler

import "net/http"

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
}

func SetupRoutes(dh *DocumentHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/document/classify", dh.HandleClassify)
	mux.HandleFunc("GET /api/document/classify", dh.HandleGetAllClassify)
	return enableCORS(mux)
}
