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
	}
	percentage, err := strconv.Atoi(value)
	if err != nil {
		http.Error(w, "value is not a number", http.StatusBadRequest)
	}
	old := debug.SetGCPercent(percentage)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"Set percantage": ` + strconv.Itoa(percentage) + `\nOld percentage: ` + strconv.Itoa(old) + `}`))
}
