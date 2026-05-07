package trending

import "time"

type TrendingResponse struct {
	ID        int       `json:"id"`
	Konten    string    `json:"konten"`
	CreatedAt time.Time `json:"created_at"`
	Score     float64   `json:"score"`
}
