package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"

	"github.com/bregydoc/gtranslate"
	"github.com/rs/cors"
)

// ======================
//  STRUTTURE DATI
// ======================

type TranslateRequest struct {
	Text  string   `json:"text"`
	To    string   `json:"to,omitempty"`
	Langs []string `json:"langs,omitempty"` // nuova: per batch
}

type TranslateResponse struct {
	TranslatedText string `json:"translatedText,omitempty"`
	Status         bool   `json:"status"`
	Message        string `json:"message"`
}

// ======================
//  HANDLER STANDARD
// ======================

func TranslateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sendErrorResponse(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if request.Text == "" || request.To == "" {
		sendErrorResponse(w, "Missing fields: text or to", http.StatusBadRequest)
		return
	}

	translated, err := gtranslate.TranslateWithParams(request.Text, gtranslate.TranslationParams{
		From: "auto",
		To:   request.To,
	})
	if err != nil {
		sendErrorResponse(w, "Translation failed", http.StatusInternalServerError)
		return
	}

	response := TranslateResponse{
		TranslatedText: translated,
		Status:         true,
		Message:        "",
	}
	sendJSONResponse(w, response, http.StatusOK)
}

// ======================
//  HANDLER BATCH
// ======================

func TranslateBatchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sendErrorResponse(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if request.Text == "" || len(request.Langs) == 0 {
		sendErrorResponse(w, "Missing text or langs array", http.StatusBadRequest)
		return
	}

	current := request.Text
	for _, lang := range request.Langs {
		translated, err := gtranslate.TranslateWithParams(current, gtranslate.TranslationParams{
			From: "auto",
			To:   lang,
		})
		if err != nil {
			log.Printf("[WARN] translation to %s failed: %v", lang, err)
			continue // prova la lingua successiva
		}
		current = translated
		time.Sleep(50 * time.Millisecond) // piccolo delay per sicurezza Google
	}

	response := TranslateResponse{
		TranslatedText: current,
		Status:         true,
		Message:        "",
	}
	sendJSONResponse(w, response, http.StatusOK)
}

// ======================
//  UTILITÀ
// ======================

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := TranslateResponse{
		Status:  false,
		Message: message,
	}
	sendJSONResponse(w, response, statusCode)
}

func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

// ======================
//  MAIN OTTIMIZZATO
// ======================

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU()) // usa tutti i core

	mux := http.NewServeMux()
	mux.HandleFunc("/translate", TranslateHandler)
	mux.HandleFunc("/translate-batch", TranslateBatchHandler) // nuovo endpoint

	c := cors.Default().Handler(mux)

	fmt.Println("🚀 Server di traduzione ottimizzato su http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", c))
}
