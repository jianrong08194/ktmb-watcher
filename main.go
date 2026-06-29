package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

const ktmbVehiclePositionURL = "https://api.data.gov.my/gtfs-realtime/vehicle-position/ktmb"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get(ktmbVehiclePositionURL)
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	io.Copy(io.Discard, resp.Body)

	json.NewEncoder(w).Encode(map[string]any{
		"status":      "ok",
		"ktmb_status": resp.StatusCode,
	})
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/health", healthHandler)

	log.Println("ktmb-watcher listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
