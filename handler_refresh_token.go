package main

import (
	"net/http"
	"time"

	"github.com/pablosukaban/go-chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type respBody struct {
		Token string `json:"token"`
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Coulnd't parse refresh token", err)
		return
	}

	refreshToken, err := cfg.db.GetRefreshToken(r.Context(), token)

	isExpired := refreshToken.ExpiresAt.UTC().Before(time.Now().UTC())
	isRevoked := refreshToken.RevokedAt.Valid

	if err != nil || isExpired || isRevoked {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	accessToken, err := auth.MakeJWT(refreshToken.UserID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Coulnd't generate access token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, respBody{
		Token: accessToken,
	})
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Coulnd't get refresh token", err)
		return
	}

	err = cfg.db.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Coulnd't revoke refresh token", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
