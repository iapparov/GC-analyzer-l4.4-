package handlers

import (
	"net/http"
	"runtime/debug"
	"strconv"
)

func SetGCHandler(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("value")
	if value == "" {
		http.Error(w, "value is empty", http.StatusBadRequest)
		return
	}
	percentage, err := strconv.Atoi(value)
	if err != nil {
		http.Error(w, "value is not a number", http.StatusBadRequest)
		return
	}
	old := debug.SetGCPercent(percentage)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"new_percentage": ` + strconv.Itoa(percentage) + `, "old_percentage": ` + strconv.Itoa(old) + `}`))
}
