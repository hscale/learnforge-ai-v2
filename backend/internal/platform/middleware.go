package platform

import (
	"fmt"
	"net/http"

	"bpms/internal/auth"
)

// RequirePlatformAdmin returns a middleware that checks the JWT for isPlatformAdmin=true.
// Must be used after tokenSvc.Middleware (which handles 401).
func RequirePlatformAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth.IsPlatformAdminFromCtx(r.Context()) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprintf(w, `{"error":"platform admin access required"}`)
			return
		}
		next.ServeHTTP(w, r)
	})
}
