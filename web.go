package main

import (
	"fmt"
	"io"
	"net/http"
)

func healthJSON() string { return "{\"ok\":true,\"agente\":\"ara1752\",\"porta\":17520}" }

func handler(w http.ResponseWriter, req *http.Request) {
	switch {
	case req.Method == "GET" && req.URL.Path == "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	case req.Method == "GET" && req.URL.Path == "/api/health":
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, healthJSON())
	case req.Method == "GET" && req.URL.Path == "/api/demo":
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, build(demoInput()).JSON())
	case req.Method == "POST" && req.URL.Path == "/api/plan":
		body, _ := io.ReadAll(req.Body)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, build(parseInput(body)).JSON())
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		fmt.Fprint(w, "{\"error\":\"not found\"}")
	}
}

func serve() error {
	fmt.Println("ARA 1752 BMX and Dirt Jump Planner at http://127.0.0.1:17520")
	return http.ListenAndServe("127.0.0.1:17520", http.HandlerFunc(handler))
}
