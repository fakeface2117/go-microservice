package httpapi

import (
	"log"
	"net/http"

	"github.com/fakeface2117/go-microservice/internal/domains"
)

func RequestIdMiddleware(genId domains.IdGenerator) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqId := genId.New()
			w.Header().Set("Request-Id", reqId)
			log.Printf("Request id (M): %s", reqId)
			ctx := WithRequestIdContext(r.Context(), reqId)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
