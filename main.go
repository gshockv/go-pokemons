package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"net.gshockv/go-pokemons/service"
)

//go:embed views/*.html
var views embed.FS

var t = template.Must(template.ParseFS(views, "views/*.html"))

func main() {
	router := http.NewServeMux()

	// GET index
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if err := t.ExecuteTemplate(w, "index.html", nil); err != nil {
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
		}
	})

	// GET pikachu
	router.HandleFunc("GET /pikachu", func(w http.ResponseWriter, r *http.Request) {
		pokeService := service.NewPokeService()

		pikachu, err := pokeService.LoadPikachu()
		if err != nil {
			http.Error(w, "Error while loading Pikachu", http.StatusInternalServerError)
		}

		if err := t.ExecuteTemplate(w, "poke_card.html", pikachu); err != nil {
			http.Error(w, "Error rendering Pikachu", http.StatusInternalServerError)
		}
	})

	router.HandleFunc("POST /poke", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Unable to parse form", http.StatusInternalServerError)
		}

		pokeName := strings.ToLower(r.FormValue("pokemon"))

		pokeService := service.NewPokeService()
		pokemon, err := pokeService.LoadPokemon(pokeName)

		if err != nil {
			http.Error(w, "Error while loading Pokemon: "+pokeName, http.StatusInternalServerError)
		}

		if err := t.ExecuteTemplate(w, "poke_card.html", pokemon); err != nil {
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
		}

	})

	server := http.Server{
		Addr:    ":3000",
		Handler: router,
	}

	fmt.Println("Listening on :3000")

	server.ListenAndServe()
}
