package middleware

import (
	"log"
	"net/http"
	"strings"

	"pengajuan-cuti/backend/internal/httpapi"
)

var corsAllowedMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodPost:    true,
	http.MethodPut:     true,
	http.MethodPatch:   true,
	http.MethodDelete:  true,
	http.MethodOptions: true,
}

var corsAllowedHeaders = map[string]bool{
	"authorization": true,
	"content-type":  true,
}

func CORS(allowedOrigins string) func(http.Handler) http.Handler {
	allowedOriginSet := make(map[string]struct{})
	for _, origin := range strings.Split(allowedOrigins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			allowedOriginSet[origin] = struct{}{}
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			if _, allowed := allowedOriginSet[origin]; !allowed {
				if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
					writeCorsError(w, http.StatusForbidden, "Origin tidak diizinkan")
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			if r.Method != http.MethodOptions || r.Header.Get("Access-Control-Request-Method") == "" {
				next.ServeHTTP(w, r)
				return
			}

			requestedMethod := strings.ToUpper(strings.TrimSpace(r.Header.Get("Access-Control-Request-Method")))
			if !corsAllowedMethods[requestedMethod] || !validCorsHeaders(r.Header.Get("Access-Control-Request-Headers")) {
				writeCorsError(w, http.StatusForbidden, "Preflight CORS tidak valid")
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
		})
	}
}

func validCorsHeaders(value string) bool {
	for _, header := range strings.Split(value, ",") {
		header = strings.ToLower(strings.TrimSpace(header))
		if header != "" && !corsAllowedHeaders[header] {
			return false
		}
	}
	return true
}

func writeCorsError(w http.ResponseWriter, status int, message string) {
	if err := httpapi.WriteJSON(w, status, message, nil, nil); err != nil {
		log.Printf("write CORS error response: %v", err)
	}
}
