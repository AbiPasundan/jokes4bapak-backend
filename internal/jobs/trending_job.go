package jobs

import (
	"context"
	"time"

	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/trending"
	"backend-jokes4bapak/internal/shared/logger"
	"go.uber.org/zap"
)

type InteractionStats struct {
	IDJoke        int
	Date          time.Time
	TotalView     int
	TotalReaction int
	TotalShare    int
}

func AggregateTrending(
	ctx context.Context,
	trendingRepo trending.Repository,
	interactionRepo interaction.Repository,
) {
	now := time.Now()
	yesterday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)

	interactions, err := interactionRepo.GetInteractionsSince(ctx, yesterday)
	if err != nil {
		logger.Log.Error("failed to get interactions", zap.Error(err))
		return
	}

	grouped := make(map[int]map[time.Time]*InteractionStats)
	for _, inter := range interactions {
		localTime := inter.CreatedAt.In(now.Location())
		date := time.Date(localTime.Year(), localTime.Month(), localTime.Day(), 0, 0, 0, 0, now.Location())
		if grouped[inter.IDJoke] == nil {
			grouped[inter.IDJoke] = make(map[time.Time]*InteractionStats)
		}
		if grouped[inter.IDJoke][date] == nil {
			grouped[inter.IDJoke][date] = &InteractionStats{IDJoke: inter.IDJoke, Date: date}
		}
		stats := grouped[inter.IDJoke][date]
		
		switch interaction.InteractionType(inter.JenisInteraksi) {
		case interaction.InteractionView:
			stats.TotalView++
		case interaction.InteractionShare:
			stats.TotalShare++
		default:
			stats.TotalReaction++
		}
	}

	for idJoke, dates := range grouped {
		for date, stats := range dates {
			score := float64(stats.TotalView)*1 + float64(stats.TotalReaction)*5 + float64(stats.TotalShare)*10
			if err := trendingRepo.UpsertDailyStats(ctx, idJoke, date, stats.TotalView, stats.TotalReaction, stats.TotalShare, score); err != nil {
				logger.Log.Error("failed to upsert stats", zap.Error(err))
			}
		}
	}
	logger.Log.Info("trending aggregation completed")
}
