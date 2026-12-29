package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Davethompson01/keppa/config"
	db "github.com/Davethompson01/keppa/database"
	"github.com/Davethompson01/keppa/internals/pi"
	"github.com/Davethompson01/keppa/route"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {

	log.Printf("Application Started")
	err := godotenv.Load(".env")
	if err != nil {

	}
	port := os.Getenv("PORT")
	if port == "" {
		log.Printf("Keppa: Failed to load port number %v", port)
	}

	db_url := os.Getenv("DB_URL")
	if db_url == "" {
		log.Fatal("Failed to load Database URL")
	}

	db, err := db.DatabaseConnection()
	if err != nil {
		log.Fatalf("Failed to Load Database connection %v", err)
	}

	for _, key := range []string{"JWT_SECRET_KEY", "PI_API_KEY"} {
		if os.Getenv(key) == "" {
			log.Fatalf("%s is not set", key)
		}
	}

	config := config.ApiConfig{
		DB: db,
		Pi: pi.NewClient(os.Getenv("PI_API_URL"), os.Getenv("PI_API_KEY")),
	}

	defer config.DB.Close()

	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",
		},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
			"X-API-Key",
		},
		ExposedHeaders:   []string{},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	routes := chi.NewRouter()
	router.Mount("/v1", routes)

	route.Register(config, routes)

	server := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}

	log.Printf("Server is already running %v", port)
	server_err := server.ListenAndServe()
	if server_err != nil {
		log.Fatal(server_err)
	}
}
