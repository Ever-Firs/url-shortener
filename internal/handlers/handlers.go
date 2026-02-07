package handlers

import (
	"URLShort/internal/models"
	"URLShort/internal/storage"
	"encoding/json"
	"net/http"

	"github.com/rs/xid"
	// "github.com/sqids/sqids-go"
)

type ShortenerHandler struct {
	storage *storage.SQLiteStorage
}

func NewShortenerHandler(storage *storage.SQLiteStorage) *ShortenerHandler {
	return &ShortenerHandler{storage: storage}
}

func (s *ShortenerHandler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var u models.ShortUrl

	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	u.ID = xid.New().String()

	if err := s.storage.SaveURL(u.ID, u.URL); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"shorturl": u.ID})
}

func (s *ShortenerHandler) GetURL(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	url, err := s.storage.GetURL(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

// func generateID() string {
// 	s, _ := sqids.New()
// 	id, _ := s.Encode([]uint64{1, 2, 3})
// 	return id
// }
