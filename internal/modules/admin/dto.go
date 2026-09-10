package admin

import "time"

type AdminLoginRequest struct {
	Username string `json:"username" binding:"required,max=50"`
	Password string `json:"password" binding:"required,max=128"`
}

type AdminLoginResponse struct {
	Token string `json:"token"`
}

type AdminMeResponse struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

type CreateJokeRequest struct {
	KontenJoke string `json:"konten_joke" binding:"required"`
	IDKategori string `json:"id_kategori" binding:"required"`
}

type UpdateJokeRequest struct {
	KontenJoke string `json:"konten_joke" binding:"required"`
	IDKategori string `json:"id_kategori" binding:"required"`
}

type AdminJokeResponse struct {
	ID         int       `json:"id"`
	Konten     string    `json:"konten"`
	IDKategori string    `json:"id_kategori"`
	CreatedAt  time.Time `json:"created_at"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}
