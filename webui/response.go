package webui

import (
	"encoding/json"
	"net/http"
	"strings"
)

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeTextList(w http.ResponseWriter, items []string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if len(items) == 0 {
		return
	}
	w.Write([]byte(strings.Join(items, "\n")))
	w.Write([]byte("\n"))
}
