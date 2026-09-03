package middleware

import (
	"errors"
	"strings"
)

func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("cabeçalho de autorização ausente")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", errors.New("formato de token inválido")
	}

	return parts[1], nil
}

    if !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("formato de token inválido")
	}

	token := strings.TrimSpace(parts[1])

	if token == "" {
		return "", errors.New("token não informado")
	}

	return token, nil
