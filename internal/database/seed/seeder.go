package seed

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// category holds seed data for a joke category.
type category struct {
	Id          string
	Name        string
	Jokes       []string
	Emote       string
	Description string
	Color       string
}

// seedCategories returns the full set of categories and their jokes.
func seedCategories() []category {
	return []category{
		{
			Id:   "absurd",
			Name: "Bapak-bapak Klasik",
			Jokes: []string{
				"Kenapa bapak-bapak suka duduk di teras? Karena kalau duduk di kursi, namanya bukan teras.",
				"Nak, tau gak bedanya kamu sama kopi? Kalau kopi bikin melek, kalau kamu bikin bapak pusing.",
				"Kenapa bapak-bapak selalu bawa koran ke WC? Karena mau bikin headline baru.",
				"Bapak: Nak, kamu tau kenapa bapak gak pernah kalah debat? Nak: Kenapa? Bapak: Karena bapak yang bayar WiFi.",
				"Istri: Pak, AC-nya rusak! Bapak: Ya udah, kipas aja. Istri: Kipasnya juga rusak! Bapak: Ya udah, tiup-tiup aja kayak lilin.",
				"Kenapa bapak-bapak kalau ketawa selalu megang perut? Karena takut perutnya copot.",
				"Bapak: Nak, besok kamu mau apa? Anak: Mau jadi orang sukses, Pak. Bapak: Bagus, tapi cuci piring dulu.",
				"Apa bedanya bapak-bapak sama Google? Google tau segalanya, bapak-bapak merasa tau segalanya.",
			},
			Emote:       "🤪",
			Description: `Jokes yang bikin mikir "hah?"`,
			Color:       "#FF6B6B",
		},
		{
			Id:   "receh",
			Name: "Tebak-tebakan",
			Jokes: []string{
				"Apa yang besar, hijau, dan kalau jatuh dari pohon bisa bikin mati? Meja biliar.",
				"Hewan apa yang paling setia? Kutu rambut, karena sampai mati dia tetap di kepala kita.",
				"Apa bedanya sarung sama kotak? Kalau sarung itu bisa dipakai, kalau kotak itu persegi.",
				"Kenapa semut gak pernah masuk rumah sakit? Karena dia masuknya ke gula.",
				"Buah apa yang gak pernah kesepian? Kelapa, karena ada teman di dalamnya (air).",
				"Ikan apa yang bisa terbang? Ikan yang ditendang.",
				"Sayur apa yang dingin banget? Kol-d.",
				"Hewan apa yang paling curang? Kuda, karena kalau lari suka pakai kuda-kuda.",
				"Apa bedanya tukang bakso sama tukang sate? Kalau tukang bakso mangkal, kalau tukang sate tusuk-tusuk.",
				"Kenapa kucing kalau jatuh selalu mendarat pakai kaki? Karena kalau pakai tangan, namanya bukan kucing.",
			},
			Emote:       "😂",
			Description: "Jokes receh yang bikin ngakak",
			Color:       "#FFD93D",
		},
		{
			Id:   "foody",
			Name: "Jokes Makanan",
			Jokes: []string{
				"Nasi goreng bilang apa ke mie goreng? Kita sama-sama digoreng, tapi nasib kita beda.",
				"Kenapa tempe selalu kalah debat? Karena dia selalu di-goreng.",
				"Bakso: Aku bulat dan berisi. Sate: Aku lurus dan menusuk hati. Indomie: Diam kalian, aku yang jadi penyelamat bangsa.",
				"Apa persamaan rendang sama mantan? Dua-duanya bikin kangen tapi susah dilupain.",
				"Kenapa nasi padang selalu PD? Karena dia tau semua orang suka dia.",
				"Tahu bilang apa ke tempe? 'Kita berdua dari kedelai, tapi kenapa nasib kita beda?'",
				"Kenapa es teh selalu diajak kemana-mana? Karena dia cocok sama siapa aja.",
				"Martabak manis bilang apa ke martabak telur? Kita saudara tapi beda genre.",
			},
			Emote:       "😋",
			Description: "Jokes yang ada makanannya tapi gk bikin jijik",
			Color:       "#F5B48F",
		},
		{
			Id:   "tech",
			Name: "Jokes Teknologi",
			Jokes: []string{
				"Kenapa programmer suka kopi? Karena tanpa kopi, mereka cuma bisa print('Hello World').",
				"WiFi bilang apa ke manusia? Tanpa aku, kamu bukan apa-apa.",
				"Bug bilang apa ke programmer? Kita ketemu lagi, bro!",
				"Apa bedanya laptop sama pacar? Laptop kalau hang tinggal restart, kalau pacar hang... selesai.",
				"Kenapa HP selalu kelelahan? Karena dia charge terus tapi gak pernah istirahat.",
				"Bapak: Nak, WiFi rumah lemot! Anak: Restart routernya, Pak. Bapak: Bapak udah restart, tetap aja lemot. Anak: Restartnya gimana? Bapak: Bapak matiin lampunya terus nyalain lagi.",
				"Kenapa programmer gak suka alam? Karena terlalu banyak bug di luar.",
				"Apa persamaan coding sama masak? Dua-duanya kalau salah satu langkah, hasilnya bisa berantakan.",
			},
			Emote:       "💻",
			Description: "Jokes khusus nerd",
			Color:       "#2C2C2C",
		},
		{
			Id:   "school",
			Name: "Jokes Sekolah",
			Jokes: []string{
				"Guru: Siapa yang bisa jawab soal ini? Murid: Saya bisa, Bu! Guru: Oke, jawab! Murid: Saya bilang saya BISA, bukan saya TAU jawabannya.",
				"Kenapa buku matematika selalu sedih? Karena penuh dengan masalah.",
				"Murid: Bu, boleh saya dihukum karena sesuatu yang tidak saya lakukan? Guru: Tentu tidak! Murid: Bagus, karena saya tidak mengerjakan PR.",
				"Apa mata pelajaran favorit ikan? Bahasa Ing-grits.",
				"Kenapa penghapus selalu cape? Karena dia selalu ngapus kesalahan orang lain.",
				"Guru: Kenapa kamu terlambat? Murid: Karena saya berangkat terlambat, Bu. Guru: Kenapa berangkat terlambat? Murid: Karena sudah terlambat, jadi gak usah buru-buru.",
				"Apa bedanya murid rajin sama murid malas? Murid rajin buka buku, murid malas buka TikTok.",
				"Kenapa papan tulis selalu di depan kelas? Karena kalau di belakang, namanya bukan papan tulis.",
			},
			Emote:       "📚",
			Description: "Lucu-lucuan masa sekolah",
			Color:       "#4ECDC4",
		},
		{
			Id:   "family",
			Name: "Jokes Keluarga",
			Jokes: []string{
				"Istri: Pak, anak kita dapat ranking 1! Bapak: Wah hebat! Ranking 1 dari berapa? Istri: Dari 1 orang, dia homeschooling.",
				"Bapak: Mama, aku sayang kamu seumur hidup. Mama: Seumur hidup siapa? Bapak: ... ya seumur hidupku lah.",
				"Anak: Pak, minta uang dong. Bapak: Uang bapak banyak di bank. Anak: Bank mana? Bapak: Bank-u yang bikin bapak kerja keras.",
				"Kenapa bapak-bapak selalu bilang 'dulu waktu bapak seumur kamu'? Karena itu satu-satunya cerita yang mereka punya.",
				"Mama: Pak, tolong cuci mobil! Bapak: Nanti aja, Ma, mobilnya belum kotor. Mama: Udah 3 bulan gak dicuci! Bapak: Tuh kan, udah 3 bulan gak dicuci aja masih jalan.",
				"Anak: Pak, besok ada rapat orangtua di sekolah. Bapak: Bapak sibuk. Anak: Tapi gurunya bilang harus datang. Bapak: Bilang guru kamu, bapak lagi rapat juga... sama bantal.",
				"Kenapa bapak-bapak suka sandal jepit? Karena itu senjata multifungsi: buat jalan, buat nampol lalat, buat nakutin anak.",
				"Bapak: Siapa yang mau es krim? Anak-anak: Akuuuuu! Bapak: Bagus, bapak juga mau. Ada yang bisa beliin?",
			},
			Emote:       "👨‍👩‍👧‍👦",
			Description: "Jokes hangat seputar keluarga",
			Color:       "#A8E6CF",
		},
		{
			Id:   "hewan",
			Name: "Jokes Hewan (Banyak Kucingnya)",
			Jokes: []string{
				"Kenapa ayam nyebrang jalan? Karena mau ke seberang. Udah, gak usah dipikirin terlalu dalam.",
				"Apa kata ikan saat menabrak tembok? Dam!",
				"Kenapa kucing gak suka main HP? Karena takut ketemu mouse.",
				"Bebek bilang apa ke penjual? Tolong jangan potong aku, aku belum siap jadi bebek goreng.",
				"Kenapa cicak selalu nempel di tembok? Karena dia gak punya kursi.",
				"Apa bedanya nyamuk sama mantan? Nyamuk kalau diusir pergi, mantan kalau diusir malah nanya 'kenapa?'",
				"Kenapa monyet suka pisang? Karena kalau suka durian, susah mangalnya.",
				"Semut bilang apa ke gajah? Minggir dong, aku mau lewat!",
			},
			Emote:       "🦁",
			Description: "Humor dunia kerja dan kantor",
			Color:       "#865C50",
		},
		{
			Id:   "work",
			Name: "Jokes Kerja 24 Jam",
			Jokes: []string{
				"Bos: Kenapa kamu terlambat? Karyawan: Karena saya berangkat setelah jam 7, Pak. Bos: Kenapa setelah jam 7? Karyawan: Karena alarm saya bunyi jam 7.",
				"Apa bedanya gaji sama hantu? Dua-duanya sama-sama ditunggu tapi gak kelihatan.",
				"Kenapa karyawan suka Senin? Kata siapa?! Gak ada yang suka Senin!",
				"Bos: Kamu harusnya sudah datang jam 8! Karyawan: Kenapa, memangnya apa yang terjadi jam 8?",
				"Kenapa meeting selalu lama? Karena orang yang harusnya kirim email malah bikin meeting.",
				"Apa persamaan kantor sama gym? Dua-duanya tempat kita capek tapi yang satu dibayar.",
				"Karyawan: Pak, saya mau minta naik gaji. Bos: Kenapa? Karyawan: Ada 3 perusahaan yang mau saya. Bos: Perusahaan mana? Karyawan: PLN, PDAM, sama Telkom. Mereka mau saya bayar tagihan.",
				"Kenapa orang kantoran suka ngopi? Karena kalau gak ngopi, yang ada malah ngomel.",
			},
			Emote:       "💼",
			Description: "Humor dunia kerja dan kantor",
			Color:       "#FF8B94",
		},
	}
}

// Run executes the database seeding process.
// It truncates existing data, then inserts categories, jokes, an admin user,
// and sample interactions with daily stats.
func Run(ctx context.Context, db *pgxpool.Pool, adminUsername, adminPassword string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// ── Truncate existing data (respecting FK order) ──────────────────────
	truncateStmts := []string{
		"TRUNCATE TABLE joke_stats_daily RESTART IDENTITY CASCADE",
		"TRUNCATE TABLE joke_interaction RESTART IDENTITY CASCADE",
		"TRUNCATE TABLE joke RESTART IDENTITY CASCADE",
		"TRUNCATE TABLE category RESTART IDENTITY CASCADE",
		"TRUNCATE TABLE admin RESTART IDENTITY CASCADE",
	}
	for _, stmt := range truncateStmts {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("truncate: %w", err)
		}
	}

	// ── Seed Admin ────────────────────────────────────────────────────────
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO admin (username, password_hash) VALUES ($1, $2)",
		adminUsername, string(hash),
	); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	fmt.Println("  ✓ Admin user seeded")

	// ── Seed Categories & Jokes ───────────────────────────────────────────
	categories := seedCategories()
	jokeIDs := []int{}

	for _, cat := range categories {
		var catID string
		err := tx.QueryRow(ctx,
			"INSERT INTO category (id_kategori, nama_kategori, emote, description, color) VALUES ($1, $2, $3, $4, $5) RETURNING id_kategori",
			cat.Id, cat.Name, cat.Emote, cat.Description, cat.Color,
		).Scan(&catID)
		if err != nil {
			return fmt.Errorf("seed category %q: %w", cat.Name, err)
		}

		for _, joke := range cat.Jokes {
			var jokeID int
			err := tx.QueryRow(ctx,
				"INSERT INTO joke (id_kategori, konten_joke) VALUES ($1, $2) RETURNING id_joke",
				catID, joke,
			).Scan(&jokeID)
			if err != nil {
				return fmt.Errorf("seed joke: %w", err)
			}
			jokeIDs = append(jokeIDs, jokeID)
		}
		fmt.Printf("  ✓ Category %q seeded (%d jokes)\n", cat.Name, len(cat.Jokes))
	}

	// ── Seed Sample Interactions ──────────────────────────────────────────
	interactionTypes := []string{"view", "ngakak", "receh", "apasih", "share"}
	guestPrefixes := []string{
		"guest_jakarta", "guest_bandung", "guest_surabaya",
		"guest_yogya", "guest_semarang", "guest_medan",
		"guest_bali", "guest_makassar", "guest_palembang",
		"guest_malang",
	}
	interactionCount := 0

	for _, jokeID := range jokeIDs {
		// Each joke gets 3-8 random interactions
		numInteractions := 3 + rand.Intn(6)
		for range numInteractions {
			guestID := fmt.Sprintf("%s_%d", guestPrefixes[rand.Intn(len(guestPrefixes))], rand.Intn(1000))
			iType := interactionTypes[rand.Intn(len(interactionTypes))]

			_, err := tx.Exec(ctx,
				`INSERT INTO joke_interaction (id_joke, guest_id, jenis_interaksi)
				 VALUES ($1, $2, $3::jenis_interaksi)
				 ON CONFLICT (guest_id, id_joke, jenis_interaksi) DO NOTHING`,
				jokeID, guestID, iType,
			)
			if err != nil {
				return fmt.Errorf("seed interaction: %w", err)
			}
			interactionCount++
		}
	}
	fmt.Printf("  ✓ %d interactions seeded\n", interactionCount)

	// ── Seed Daily Stats ──────────────────────────────────────────────────
	today := time.Now().Truncate(24 * time.Hour)
	statsCount := 0

	for _, jokeID := range jokeIDs {
		// Stats for the past 7 days
		for d := range 7 {
			date := today.AddDate(0, 0, -d)
			totalView := rand.Intn(100) + 10
			totalReaction := rand.Intn(50) + 5
			totalShare := rand.Intn(20)
			score := float64(totalView)*0.3 + float64(totalReaction)*0.5 + float64(totalShare)*0.2

			_, err := tx.Exec(ctx,
				`INSERT INTO joke_stats_daily (id_joke, tanggal, total_view, total_reaction, total_share, score)
				 VALUES ($1, $2, $3, $4, $5, $6)
				 ON CONFLICT (id_joke, tanggal) DO NOTHING`,
				jokeID, date, totalView, totalReaction, totalShare, score,
			)
			if err != nil {
				return fmt.Errorf("seed stats: %w", err)
			}
			statsCount++
		}
	}
	fmt.Printf("  ✓ %d daily stats records seeded\n", statsCount)

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
