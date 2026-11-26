package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Order struct {
	ID      int     `json:"id"`
	Item    string  `json:"item"`
	Total   float64 `json:"total"`
	Status  string  `json:"status"`
	Created string  `json:"created"`
}

func main() {
	os.MkdirAll("/data", 0755)
	db, _ := sql.Open("sqlite", "/data/orders.db")
	db.Exec("CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY AUTOINCREMENT, item TEXT, total REAL, status TEXT, created TEXT)")

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			if o.Status == "" { o.Status = "PENDIENTE" }
			o.Created = time.Now().Format("2006-01-02 15:04:05")
			res, _ := db.Exec("INSERT INTO orders (item, total, status, created) VALUES (?,?,?,?)", o.Item, o.Total, o.Status, o.Created)
			id, _ := res.LastInsertId()
			o.ID = int(id)
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(o)
		} else {
			rows, _ := db.Query("SELECT id, item, total, status, created FROM orders")
			defer rows.Close()
			list := []Order{}
			for rows.Next() {
				var o Order
				rows.Scan(&o.ID, &o.Item, &o.Total, &o.Status, &o.Created)
				list = append(list, o)
			}
			json.NewEncoder(w).Encode(list)
		}
	})

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := strings.TrimPrefix(r.URL.Path, "/orders/")
		switch r.Method {
		case "GET":
			var o Order
			err := db.QueryRow("SELECT id, item, total, status, created FROM orders WHERE id=?", id).Scan(&o.ID, &o.Item, &o.Total, &o.Status, &o.Created)
			if err != nil { w.WriteHeader(404); w.Write([]byte(`{"error":"No encontrado"}`)); return }
			json.NewEncoder(w).Encode(o)
		case "PUT":
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			db.Exec("UPDATE orders SET status=? WHERE id=?", o.Status, id)
			w.Write([]byte(`{"updated":true}`))
		case "DELETE":
			db.Exec("DELETE FROM orders WHERE id=?", id)
			w.Write([]byte(`{"deleted":true}`))
		}
	})

	fmt.Println("Orders API escuchando en puerto 8002...")
	http.ListenAndServe(":8002", nil)
}