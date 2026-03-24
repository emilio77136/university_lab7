package main

import (
	"context"
	"net/http"
	"time"
	"strconv"
	"strings"
)

// GET /courses — still reads from memory (not yet migrated to the DB).
func (app *application) listCourses(w http.ResponseWriter, r *http.Request) {
	query := `
	SELECT code, title, credits, enrolled
	FROM courses
	ORDER BY code`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		err := rows.Scan(&c.Code, &c.Title, &c.Credits, &c.Enrolled)
		if err != nil {
			app.serverError(w, err)
			return
		}
		courses = append(courses, c)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}
	app.writeJSON(w, http.StatusOK, envelope{"courses": courses}, nil)
}

// GET /health
func (app *application) health(w http.ResponseWriter, r *http.Request) {

	// ⑧  Ping the database so the health check is genuinely meaningful.
	//     Same two-layer context pattern: r.Context() as parent, hard deadline on top.
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.PingContext(ctx)
	dbStatus := "reachable"
	if err != nil {
		dbStatus = "unreachable: " + err.Error()
	}

	extra := http.Header{"Cache-Control": []string{"public, max-age=30"}}
	err = app.writeJSON(w, http.StatusOK, envelope{
		"status":    "available",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, extra)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /headers
func (app *application) echoHeaders(w http.ResponseWriter, r *http.Request) {
	received := make(map[string]string, len(r.Header))
	for name, values := range r.Header {
		received[name] = strings.Join(values, ", ")
	}
	extra := http.Header{"X-Total-Headers": []string{strconv.Itoa(len(received))}}
	err := app.writeJSON(w, http.StatusOK, envelope{
		"headers_received": received,
		"count":            len(received),
	}, extra)
	if err != nil {
		app.serverError(w, err)
	}
}
