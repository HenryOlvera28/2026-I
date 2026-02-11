package data

import (
	"context"
	_ "embed"

	"github.com/bluecontor/test-2026-i/internal/log"
	"github.com/bluecontor/test-2026-i/internal/store"
)

//go:embed seed.json
var seedMovies []byte

func InitSeed() *store.MemoryStore {
	s, err := store.NewMemoryStoreFromSeed(seedMovies)
	if err != nil {
		log.Error(context.Background(), "failed to load seed", map[string]any{"error": err})
		return &store.MemoryStore{}
	}
	s.SeedShowtimes()
	return s
}

func GetTickets() {}
