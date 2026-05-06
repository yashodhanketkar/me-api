package middlewares

import "net/http"

func Cache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Cache-Control", "public, max-age=7200")
		}

		next.ServeHTTP(w, r)
	})
}
