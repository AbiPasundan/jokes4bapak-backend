package joke

import "time"

type JokeResponse struct {
	ID         int       `json:"id"`
	Konten     string    `json:"konten"`
	Kategori   string    `json:"kategori"`
	IDKategori string    `json:"id_kategori"`
	CreatedAt  time.Time `json:"created_at"`
}

type JokeListResponse struct {
	Data []JokeResponse `json:"data"`
	Meta MetaResponse   `json:"meta"`
}

type MetaResponse struct {
	Page      int `json:"page"`
	TotalPage int `json:"total_page"`
}

type CategoryResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	TotalJokes  int    `json:"total_jokes"`
}

type CategoryListResponse []CategoryResponse

type CreateJokeRequest struct {
	Konten   string `json:"konten" binding:"required"`
	Kategori string `json:"kategori" binding:"required"`
}

type UpdateJokeRequest struct {
	Konten   string `json:"konten" binding:"required"`
	Kategori string `json:"kategori" binding:"required"`
}
