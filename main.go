package main

import (
    "encoding/json"
    "net/http"
)

type Menu struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
    Type  string  `json:"type"`
}

var menus = []Menu{
    {ID: 1, Name: "ต้มยำกุ้ง", Price: 120, Type: "soup"},
    {ID: 2, Name: "พิซซ่าฮาวายเอี้ยน", Price: 199, Type: "pizza"},
    {ID: 3, Name: "พิซซ่าเห็ด", Price: 179, Type: "pizza"},
}

var nextID = 4

func listMenu(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(menus)
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /menu", listMenu)
    http.ListenAndServe(":8080", withCORS(mux))
}

func withCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
        w.Header().Set("Access-Control-Allow-Methods",
            "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}