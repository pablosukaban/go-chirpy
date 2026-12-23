package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"
	"github.com/pablosukaban/go-chirpy/internal/database"
)

func (cfg *apiConfig) handlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	authorID, err := authorIDFromRequest(r)
	sortOpt := sortOptionFromRequest(r)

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

	// slices.SortFunc(chirps, func(a database.Chirp, b database.Chirp) int {
	// 	if sortOpt == "asc" {
	// 		return 1
	// 	}
	// 	return -1
	// })
	sort.Slice(chirps, func(i, j int) bool {
		if sortOpt == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		}
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})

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

func sortOptionFromRequest(r *http.Request) string {
	sortString := r.URL.Query().Get("sort")
	if sortString == "" {
		return "asc"
	}
	return sortString
}
