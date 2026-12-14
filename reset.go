package main

import "net/http"

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)

	if cfg.platform == "dev" {
		err := cfg.db.ClearUsers(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn\t reset users", err)
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusForbidden)
	}
}
