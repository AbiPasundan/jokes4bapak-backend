package joke

import "time"

type Joke struct {
	IDJoke       int
	KontenJoke   string
	CreatedAt    time.Time
	NamaKategori string
	IDKategori   string
}

type Category struct {
	IDKategori   string
	NamaKategori string
	Emote        string
	Description  string
	Color        string
	CreatedAt    time.Time
	TotalJokes   int
}
