package interaction

type InteractionRequest struct {
	IDJoke  int    `json:"id_joke" binding:"required"`
	GuestID string `json:"guest_id" binding:"required"`
	Jenis   string `json:"jenis" binding:"required,oneof=view ngakak receh apasih share"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}
