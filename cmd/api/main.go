package main

import (
	"encoding/json"
	"log"
	"net/http"
	"rinha-backend-2026/internal/fraud"
)

type Message struct {
	Text string `json:"text"`
}

type app struct {
	normalization fraud.Normalization
	mccRisk       map[string]float32
	dataset       fraud.Dataset
}

func main() {
	application, err := newApp()
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /ready", readyHandler)
	http.HandleFunc("POST /fraud-score", application.fraudDetectHandler)

	log.Println("API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func newApp() (*app, error) {
	normalization, err := fraud.LoadNormalization("resources/normalization.json")
	if err != nil {
		return nil, err
	}

	mccRisk, err := fraud.LoadMccRisk("resources/mcc_risk.json")
	if err != nil {
		return nil, err
	}

	dataset, err := fraud.LoadDatasetBinary("resources/vectors.u16", "resources/labels.bin")
	if err != nil {
		return nil, err
	}

	return &app{
		normalization: normalization,
		mccRisk:       mccRisk,
		dataset:       dataset,
	}, nil
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ready"))
}

func (a *app) fraudDetectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req fraud.FraudRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	vector, err := fraud.Vectorize(req, a.normalization, a.mccRisk)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	score := fraud.SearchTop5(vector, a.dataset)

	response := fraud.FraudResponse{
		Approved:   score < 0.6,
		FraudScore: score,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
