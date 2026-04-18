package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/fakeface2117/go-microservice/internal/domains"
)

type dateTimeResponse struct {
	DateTime string `json:"datetime"`
}

func CreateDatetimeHandler(dtService *domains.DateTimeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf(
			"request_id=%s, method=%s, path=%s",
			RequestIdFromContext(r.Context()),
			r.Method,
			r.URL.Path,
		)

		ts := dtService.CurrentTimestamp()
		t := time.Unix(ts, 0).UTC()
		isoTime := t.Format(time.RFC3339)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(dateTimeResponse{DateTime: isoTime})

	}
}
