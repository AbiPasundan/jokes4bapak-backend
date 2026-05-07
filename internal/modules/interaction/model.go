package interaction

import "time"

type InteractionType string

const (
	InteractionView   InteractionType = "view"
	InteractionNgakak InteractionType = "ngakak"
	InteractionReceh  InteractionType = "receh"
	InteractionApasih InteractionType = "apasih"
	InteractionShare  InteractionType = "share"
)

var ValidInteractionTypes = []InteractionType{
	InteractionView, InteractionNgakak, InteractionReceh, InteractionApasih, InteractionShare,
}

type Interaction struct {
	IDInteraction  int
	IDJoke         int
	GuestID        string
	JenisInteraksi string
	CreatedAt      time.Time
}
