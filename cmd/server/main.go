package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID int `json:"id"`
}

type Track struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Title  string `json:"title"`
}

type Playlist struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Title  string `json:"title"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var (
		users     []User
		tracks    []Track
		playlists []Playlist
		mu        sync.Mutex
	)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		id := rand.IntN(1_000_000)
		for userIDExists(users, id) {
			id = rand.IntN(1_000_000)
		}
		user := User{ID: id}
		users = append(users, user)
		mu.Unlock()

		writeJSON(w, http.StatusCreated, user)
	})
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		writeJSON(w, http.StatusOK, users)
		mu.Unlock()
	})
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		mu.Lock()
		var foundUser User
		found := false
		for _, user := range users {
			if user.ID == id {
				foundUser = user
				found = true
				break
			}
		}
		mu.Unlock()

		if !found {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, foundUser)
	})
	mux.HandleFunc("POST /users/{userID}/tracks", func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.Atoi(r.PathValue("userID"))
		if err != nil {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		var input struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		input.Title = strings.TrimSpace(input.Title)
		if input.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}

		mu.Lock()
		if !userIDExists(users, userID) {
			mu.Unlock()
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		trackID := rand.IntN(1_000_000)
		for trackIDExists(tracks, trackID) {
			trackID = rand.IntN(1_000_000)
		}
		track := Track{ID: trackID, UserID: userID, Title: input.Title}
		tracks = append(tracks, track)
		mu.Unlock()

		writeJSON(w, http.StatusCreated, track)
	})
	mux.HandleFunc("POST /users/{userID}/playlists", func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.Atoi(r.PathValue("userID"))
		if err != nil {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		var input struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		input.Title = strings.TrimSpace(input.Title)
		if input.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}

		mu.Lock()
		if !userIDExists(users, userID) {
			mu.Unlock()
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		playlistID := rand.IntN(1_000_000)
		for playlistIDExists(playlists, playlistID) {
			playlistID = rand.IntN(1_000_000)
		}
		playlist := Playlist{ID: playlistID, UserID: userID, Title: input.Title}
		playlists = append(playlists, playlist)
		mu.Unlock()

		writeJSON(w, http.StatusCreated, playlist)
	})
	mux.HandleFunc("GET /users/{userID}/playlists", func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.Atoi(r.PathValue("userID"))
		if err != nil {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		mu.Lock()
		if !userIDExists(users, userID) {
			mu.Unlock()
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		userPlaylists := make([]Playlist, 0)
		for _, playlist := range playlists {
			if playlist.UserID == userID {
				userPlaylists = append(userPlaylists, playlist)
			}
		}
		mu.Unlock()

		writeJSON(w, http.StatusOK, userPlaylists)
	})
	mux.HandleFunc("GET /users/{userID}/tracks", func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.Atoi(r.PathValue("userID"))
		if err != nil {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		mu.Lock()
		if !userIDExists(users, userID) {
			mu.Unlock()
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		userTracks := make([]Track, 0)
		for _, track := range tracks {
			if track.UserID == userID {
				userTracks = append(userTracks, track)
			}
		}
		mu.Unlock()

		writeJSON(w, http.StatusOK, userTracks)
	})

	addr := ":" + port
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func userIDExists(users []User, id int) bool {
	for _, user := range users {
		if user.ID == id {
			return true
		}
	}
	return false
}

func playlistIDExists(playlists []Playlist, id int) bool {
	for _, playlist := range playlists {
		if playlist.ID == id {
			return true
		}
	}
	return false
}

func trackIDExists(tracks []Track, id int) bool {
	for _, track := range tracks {
		if track.ID == id {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}
