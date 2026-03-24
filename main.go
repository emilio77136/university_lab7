package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type application struct {
	db *sql.DB
}

func main() {

	dsn := "postgres://postgres:postgres@localhost:5432/university?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := app.routes()

	log.Println("Starting server on :4000")
	log.Println()
	log.Println("  GET    /students")
	log.Println("  GET    /students/{id}")
	log.Println("  POST   /students")
	log.Println("  PUT    /students/{id}")
	log.Println("  DELETE /students/{id}")
	log.Println("  GET    /courses")
	log.Println("  GET    /health")
	log.Println("  GET    /headers")

	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
