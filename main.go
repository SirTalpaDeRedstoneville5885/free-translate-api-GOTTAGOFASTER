package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/bregydoc/gtranslate"
	"github.com/rs/cors"
)

// Strutture dati per richiesta e risposta (identiche all'originale)
type TranslateRequest struct {
	Text string `json:"text"`
	To   string `json:"to"`
}

type TranslateResponse struct {
	TranslatedText string `json:"translatedText,omitempty"`
	Status         bool   `json:"status"`
	Message        string `json:"message"`
}

// Cache in memoria per evitare richieste duplicate
var cache = sync.Map{}

// Client HTTP globale per connessioni persistenti
var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxConnsPerHost:     100,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
		ForceAttemptHTTP2:   true,
	},
}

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
		sendErrorResponse(w, "Missing 'text' or 'to' field", http.StatusBadRequest)
		return
	}

	cacheKey := fmt.Sprintf("%s_%s", request.Text, request.To)
	if cached, ok := cache.Load(cacheKey); ok {
		sendJSONResponse(w, TranslateResponse{
			TranslatedText: cached.(string),
			Status:         true,
			Message:        "from_cache",
		}, http.StatusOK)
		return
	}

	// Traduzione effettiva (usa gtranslate)
	translated, err := gtranslate.TranslateWithParams(request.Text, gtranslate.TranslationParams{
		From: "auto",
		To:   request.To,
	})
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("Translation failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Salva nella cache
	cache.Store(cacheKey, translated)

	sendJSONResponse(w, TranslateResponse{
		TranslatedText: translated,
		Status:         true,
		Message:        "",
	}, http.StatusOK)
}

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	sendJSONResponse(w, TranslateResponse{
		Status:  false,
		Message: message,
	}, statusCode)
}

func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON: %v", err)
	}
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU()) // usa tutti i core
	mux := http.NewServeMux()
	mux.HandleFunc("/translate", TranslateHandler)

	// CORS + server più performante
	handler := cors.New(cors.Options{
		AllowedMethods:   []string{"POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
	}).Handler(mux)

	server := &http.Server{
		Addr:              ":8000",
		Handler:           handler,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       90 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
	}

	fmt.Println("🚀 Server di traduzione ottimizzato su http://localhost:8000")
	log.Fatal(server.ListenAndServe())
}
