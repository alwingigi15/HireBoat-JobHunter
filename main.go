// HireBoat backend – free job search helper (accounts with login, data stored in PostgreSQL).
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"time"
	_ "time/tzdata" // embed the time-zone database (needed on Windows)

	"hireboat/config"
	"hireboat/routes"
	"hireboat/scheduler"
	mservice "hireboat/service"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/urfave/negroni"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	// Connect to PostgreSQL (settings in .env) and create the tables
	if _, err := config.DbConnection(); err != nil {
		log.Fatal("cannot open database:", err)
	}
	defer config.CloseDb()

	SearchService := mservice.SearchServiceInterface(&mservice.SearchService{})
	SearchService.BackfillCountry()
	log.Printf("job sources: %v", SearchService.SourceNames())

	// Automatic morning / evening searches
	cron := scheduler.Start(cfg)
	defer cron.Stop()

	router := mux.NewRouter()
	routes.MasterRoutes(router, filepath.Join("..", "frontend", "dist"))

	fmt.Println("Starting to walk through registered routes...")
	err = router.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		pathTemplate, err := route.GetPathTemplate()
		if err != nil {
			return nil // the frontend catch-all has no path template
		}
		methods, _ := route.GetMethods()
		fmt.Println("Registered route:", methods, pathTemplate)
		return nil
	})
	if err != nil {
		fmt.Printf("Error walking through routes: %v\n", err)
	}

	// Only the Vite dev server may call the API from another origin (with the login cookie).
	myCors := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
	})

	n := negroni.New(negroni.NewRecovery(), negroni.NewLogger())
	n.Use(myCors)
	n.UseHandler(router)

	server := http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           n,
		ReadHeaderTimeout: 15 * time.Second,
	}

	fmt.Printf("HireBoat is running on http://localhost:%s\n", cfg.Port)
	if cfg.Host != "127.0.0.1" && cfg.Host != "localhost" {
		log.Printf("NOTE: HOST=%s – other devices on your network can open HireBoat (they need an account to see anything)", cfg.Host)
	}
	if err := server.ListenAndServe(); err != nil {
		fmt.Println("Error:", err)
	}
}
