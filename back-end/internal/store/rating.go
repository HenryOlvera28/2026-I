package store

import "math"

func (s *MemoryStore) GetMovieAverageRating(movieID int64) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	m, ok := s.ratingsByMovie[movieID]
	if !ok || len(m) == 0 {
		return 0
	}

	sum := 0
	count := 0
	for _, v := range m {
		sum += v
		count++
	}

	if count == 0 {
		return 0
	}

	return round1(float64(sum) / float64(count))
}

func round1(x float64) int64 {
	return int64(math.Round(x))
}
