package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type User struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	City        string `json:"city"`
	TotalOrders int    `json:"total_orders"`
}

func main() {
	dsn := "postgres://postgres:postgres@localhost:5432/go-practice5?sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to Database:", err)
	}
	defer db.Close()

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		city := r.URL.Query().Get("city")
		limit := r.URL.Query().Get("limit")
		offset := r.URL.Query().Get("offset")

		query := `
			SELECT u.id, u.name, u.city, COUNT(o.id) AS total_orders FROM users u LEFT JOIN orders o ON u.id = o.user_id
		`

		var params []interface{}
		var conditions []string

		if city != "" {
			params = append(params, city)
			conditions = append(conditions, fmt.Sprintf("u.city = $%d", len(params)))
		}

		if len(conditions) > 0 {
			query += " WHERE " + strings.Join(conditions, " AND ")
		}

		query += `
			GROUP BY u.id
			ORDER BY total_orders DESC, u.id DESC
		`

		if limit != "" {
			params = append(params, limit)
			query += fmt.Sprintf(" LIMIT $%d", len(params))
		}

		if offset != "" {
			params = append(params, offset)
			query += fmt.Sprintf(" OFFSET $%d", len(params))
		}

		rows, err := db.Query(query, params...)
		if err != nil {
			http.Error(w, "Database query failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.City, &u.TotalOrders); err != nil {
				http.Error(w, "Error scanning row: "+err.Error(), http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}

		queryTime := time.Since(start)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Query-Time", queryTime.String())

		json.NewEncoder(w).Encode(users)
	})

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
