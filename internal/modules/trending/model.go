package trending

import "time"

type TrendingJoke struct {
	IDJoke     int
	KontenJoke string
	CreatedAt  time.Time
	TotalScore float64
}

type DailyStats struct {
	IDJoke        int
	Tanggal       time.Time
	TotalView     int
	TotalReaction int
	TotalShare    int
	Score         float64
}
