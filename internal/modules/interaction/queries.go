package interaction

const (
	queryCreateInteraction = `
		INSERT INTO joke_interaction (id_joke, guest_id, jenis_interaksi)
		VALUES ($1, $2, $3)
	`

	queryCheckDuplicateInteraction = `
		SELECT EXISTS (
			SELECT 1 FROM joke_interaction
			WHERE guest_id = $1 AND id_joke = $2 AND jenis_interaksi = $3
		)
	`

	queryGetRecentInteractions = `
		SELECT id_interaction, id_joke, guest_id, jenis_interaksi, created_at FROM joke_interaction
		WHERE created_at >= NOW() - ($1::int * INTERVAL '1 second')
	`

	queryGetInteractionsSince = `
		SELECT id_interaction, id_joke, guest_id, jenis_interaksi, created_at FROM joke_interaction
		WHERE created_at >= $1
	`
)
