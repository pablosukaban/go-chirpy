package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marhaling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}
	if code > 499 {
		log.Printf("Responding with 5xx error: %s", msg)
	}

	type errorBody struct {
		Error string `json:"error"`
	}

	respondWithJSON(w, code, errorBody{
		Error: msg,
	})

	// dat, err := json.Marshal(body)
	//
	//	if err != nil {
	//		log.Printf("Error marshalling JSON: %s", err)
	//		w.WriteHeader(500)
	//		return
	//	}
	//
	// w.WriteHeader(code)
	// w.Write(dat)
}
