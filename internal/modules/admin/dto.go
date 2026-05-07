package admin

type AdminLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AdminLoginResponse struct {
	Token string `json:"token"`
}

type CreateJokeRequest struct {
	KontenJoke string `json:"konten_joke" binding:"required"`
	IDKategori string `json:"id_kategori" binding:"required"`
}

type UpdateJokeRequest struct {
	KontenJoke string `json:"konten_joke" binding:"required"`
	IDKategori string `json:"id_kategori" binding:"required"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}
