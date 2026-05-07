package interaction

import (
	"context"
	"fmt"

	"backend-jokes4bapak/internal/modules/joke"
)

type Service interface {
	AddInteraction(ctx context.Context, req *InteractionRequest) error
}

type service struct {
	interactionRepo Repository
	jokeRepo        joke.Repository
}

func NewService(interactionRepo Repository, jokeRepo joke.Repository) Service {
	return &service{
		interactionRepo: interactionRepo,
		jokeRepo:        jokeRepo,
	}
}

func (s *service) AddInteraction(ctx context.Context, req *InteractionRequest) error {
	// Validate interaction type
	valid := false
	for _, t := range ValidInteractionTypes {
		if InteractionType(req.Jenis) == t {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid interaction type")
	}

	// Check joke exists
	if _, err := s.jokeRepo.GetJokeByID(ctx, req.IDJoke); err != nil {
		return fmt.Errorf("joke not found")
	}

	// Check duplicate
	exists, err := s.interactionRepo.CheckDuplicateInteraction(ctx, req.GuestID, req.IDJoke, req.Jenis)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("duplicate interaction")
	}

	return s.interactionRepo.CreateInteraction(ctx, req.IDJoke, req.GuestID, req.Jenis)
}
