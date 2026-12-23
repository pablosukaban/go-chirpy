package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/pablosukaban/go-chirpy/internal/database"
)

func (cfg *apiConfig) handlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	authorID, err := authorIDFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid author ID", err)
		return
	}

	var chirps []database.Chirp

	if authorID != uuid.Nil {
		chirps, err = cfg.db.GetChirpsByAuthorId(r.Context(), authorID)
	} else {
		chirps, err = cfg.db.GetChirps(r.Context())
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps for author", err)
		return
	}

	params := []ChirpToSend{}

	for _, c := range chirps {
		params = append(params, convertChirp(c))
	}

	respondWithJSON(w, http.StatusOK, params)
}

func (cfg *apiConfig) handlerChirpsGetByID(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")

	chirpUUID, err := uuid.Parse(chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't parse id of chirp:"+chirpID, err)
		return
	}
	chirp, err := cfg.db.GetChirpsById(r.Context(), chirpUUID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find chirp with id:"+chirpID, err)
		return
	}

	respondWithJSON(w, http.StatusOK, convertChirp(chirp))
}

func authorIDFromRequest(r *http.Request) (uuid.UUID, error) {
	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		return uuid.Nil, nil
	}
	authorUUID, err := uuid.Parse(authorIDString)
	if err != nil {
		return uuid.Nil, err
	}

	return authorUUID, nil
}
