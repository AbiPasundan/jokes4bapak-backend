package joke

const (
	queryGetJokes = `
		SELECT j.id_joke, j.konten_joke, j.created_at, c.nama_kategori, c.id_kategori
		FROM joke j
		JOIN category c ON j.id_kategori = c.id_kategori
		WHERE (j.id_kategori = $1 OR $1 = '')
		AND (j.konten_joke ILIKE '%' || $2 || '%' ESCAPE '\' OR $2 = '')
		ORDER BY j.created_at DESC
		LIMIT $3 OFFSET $4
	`

	queryCountJokes = `
		SELECT COUNT(*) FROM joke j
		WHERE (j.id_kategori = $1 OR $1 = '')
		AND (j.konten_joke ILIKE '%' || $2 || '%' ESCAPE '\' OR $2 = '')
	`

	queryGetJokeByID = `
		SELECT j.id_joke, j.konten_joke, j.created_at, c.nama_kategori, c.id_kategori
		FROM joke j
		JOIN category c ON j.id_kategori = c.id_kategori
		WHERE j.id_joke = $1
	`

	queryGetRandomJoke = `
		SELECT j.id_joke, j.konten_joke, j.created_at, c.nama_kategori, c.id_kategori
		FROM joke j
		JOIN category c ON j.id_kategori = c.id_kategori
		ORDER BY RANDOM() LIMIT 1
	`

	queryCreateJoke = `
		INSERT INTO joke (id_kategori, konten_joke)
		VALUES ($1, $2)
		RETURNING id_joke, id_kategori, konten_joke, created_at
	`

	queryUpdateJoke = `
		UPDATE joke SET konten_joke = $2, id_kategori = $3 WHERE id_joke = $1
	`

	queryDeleteJoke = `
		DELETE FROM joke WHERE id_joke = $1
	`

	queryGetCategories = `
		SELECT c.id_kategori, c.nama_kategori, c.emote, c.description, c.color, c.created_at, COUNT(j.id_joke)::int as total_jokes
		FROM category c
		LEFT JOIN joke j ON j.id_kategori = c.id_kategori
		GROUP BY c.id_kategori, c.nama_kategori, c.emote, c.description, c.color, c.created_at
		ORDER BY c.nama_kategori
	`

	queryGetJokesByCategoryID = `
		SELECT j.id_joke, j.konten_joke, j.created_at, c.nama_kategori, c.id_kategori
		FROM joke j
		JOIN category c ON j.id_kategori = c.id_kategori
		WHERE c.id_kategori = $1 ORDER BY j.created_at DESC
	`
)
