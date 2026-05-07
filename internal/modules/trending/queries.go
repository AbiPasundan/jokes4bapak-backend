package trending

const (
	queryUpsertDailyStats = `
		INSERT INTO joke_stats_daily (id_joke, tanggal, total_view, total_reaction, total_share, score)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id_joke, tanggal)
		DO UPDATE SET
			total_view = EXCLUDED.total_view,
			total_reaction = EXCLUDED.total_reaction,
			total_share = EXCLUDED.total_share,
			score = EXCLUDED.score
	`

	queryGetTrendingJokes = `
		SELECT j.id_joke, j.konten_joke, j.created_at, SUM(js.score)::double precision as total_score
		FROM joke_stats_daily js
		JOIN joke j ON js.id_joke = j.id_joke
		WHERE js.tanggal >= $1
		GROUP BY j.id_joke, j.konten_joke, j.created_at
		ORDER BY total_score DESC LIMIT 100
	`
)
