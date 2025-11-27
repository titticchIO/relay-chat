package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func GetAuthenticatedId(r *http.Request) (int, error) {
	authHeader := r.Header.Get("Authorization")
	// 1. Controlla che l'header esista e inizi con "Bearer "
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return 0, errors.New("token missing or invalid format")
	}

	// 2. Estrai il token vero e proprio
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	// 3. Converti in intero e gestisci l'errore
	id, err := strconv.Atoi(token)
	if err != nil {
		return 0, errors.New("token is not a valid user ID")
	}

	return id, nil
}
