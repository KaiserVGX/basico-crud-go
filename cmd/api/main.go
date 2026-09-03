package main

import (
	"basico-crud-go/infra/auth"
	"basico-crud-go/infra/database"
	"basico-crud-go/internal/modules/categoria"
	"basico-crud-go/internal/modules/produto"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	context := context.Background()
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Erro ao carregar arquivo .env")
	}

	url := os.Getenv("DATABASE_URL")

	if url == "" {
		log.Fatal("DATABASE_URL não foi definida")
	}

	db, err := database.NewPostgresPool(url, context)

	if err != nil {
		log.Fatal("Erro de conexão", err)
	}

	defer db.Close()

	_, err = auth.NewKeycloak(context)

	if err != nil {
		log.Fatal("Erro ao configurar Keycloak:", err)
	}

	router := chi.NewRouter()

	categoria.NewRegisterModule(db, router)
	produto.NewRegisterModule(db, router)

	log.Println(
		"Servidor executando em http://localhost:8082",
	)

	err = http.ListenAndServe(
		":8082",
		router,
	)

	if err != nil {
		log.Fatal(err)
	}
}
