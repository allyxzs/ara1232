package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const porta = 12320

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1232", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"input": demoInput, "result": demoSPC()})
	})
	mux.HandleFunc("/api/spc", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		var in SPCInput
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000))
		if err := dec.Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		res, err := computeSPC(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func serve() error {
	p := porta
	if v := os.Getenv("PORT"); v != "" {
		fmt.Sscan(v, &p)
	}
	fmt.Printf("ARA 1232 at http://127.0.0.1:%d\n", p)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", p), handler())
}
