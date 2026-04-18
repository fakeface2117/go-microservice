package main

import (
	"log"
	"net/http"

	"github.com/fakeface2117/go-microservice/internal/domains"
	"github.com/fakeface2117/go-microservice/internal/infrastructure"
	"github.com/fakeface2117/go-microservice/internal/infrastructure/sqlite"
	"github.com/fakeface2117/go-microservice/internal/protocol/httpapi"
)

func buildHTTPHandler() http.Handler {
	idGenerator := infrastructure.UUIDGenerator{}
	clock := infrastructure.SystemClock{}
	clockService := domains.NewDatetimeService(clock)

	db, err := sqlite.OpenConnection("app.db")
	if err != nil {
		log.Fatal(err)
	}
	sqliteClock := sqlite.NewSqlite(db)
	slqiteclockService := domains.NewDatetimeService(sqliteClock)

	mux := http.NewServeMux()

	mux.Handle("GET /", httpapi.CreateDatetimeHandler(clockService))

	mux.Handle("GET /sql", httpapi.CreateDatetimeHandler(slqiteclockService))

	var handler http.Handler = mux
	handler = httpapi.RequestIdMiddleware(idGenerator)(handler)

	return handler
}
