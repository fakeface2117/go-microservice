package sqlite

import (
	"database/sql"
	"time"
)

type SqliteClock struct {
	db *sql.DB
}

func NewSqlite(db *sql.DB) *SqliteClock {
	return &SqliteClock{db: db}
}

func (s *SqliteClock) NowUnix() int64 {
	t := s.getTimeFromCurrentTimestamp()
	return t.UTC().Unix()
}

func (s *SqliteClock) getTimeFromCurrentTimestamp() time.Time {
	var ts string
	if err := s.db.QueryRow("SELECT CURRENT_TIMESTAMP;").Scan(&ts); err != nil {
		panic(err)
	}
	t, err := time.Parse(time.DateTime, ts)
	if err != nil {
		panic(err)
	}
	return t
}
