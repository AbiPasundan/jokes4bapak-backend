package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/database"
	"backend-jokes4bapak/internal/database/seed"
)

func main() {
	fmt.Println("🌱 Jokes2Bapak Database Seeder")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	cfg, err := config.Load()
	if err != nil {
		fmt.Println("❌ Config error:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Println("❌ Database connection error:", err)
		os.Exit(1)
	}
	defer db.Close()

	fmt.Println("📦 Connected to database")
	fmt.Println("🔄 Seeding data...")
	fmt.Println()

	if err := seed.Run(ctx, db, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		fmt.Println()
		fmt.Println("❌ Seed failed:", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("✅ Database seeded successfully!")
}
