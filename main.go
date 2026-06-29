package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	gtfs "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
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

func vehiclePositionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	resp, err := http.Get(ktmbVehiclePositionURL)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	feed := &gtfs.FeedMessage{}
	if err := proto.Unmarshal(body, feed); err != nil {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to parse GTFS-realtime feed: " + err.Error()})
		return
	}

	jsonBytes, err := protojson.Marshal(feed)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Write(jsonBytes)
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/vehicle-positions", vehiclePositionsHandler)

	log.Println("ktmb-watcher listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
