package interaction

import (
	"context"
	"errors"

	"backend-jokes4bapak/internal/modules/joke"
)

var (
	ErrInvalidInteractionType = errors.New("invalid interaction type")
	ErrJokeNotFound           = errors.New("joke not found")
	ErrDuplicateInteraction   = errors.New("duplicate interaction")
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
		return ErrInvalidInteractionType
	}

	// Check joke exists
	if _, err := s.jokeRepo.GetJokeByID(ctx, req.IDJoke); err != nil {
		return ErrJokeNotFound
	}

	// Check duplicate
	exists, err := s.interactionRepo.CheckDuplicateInteraction(ctx, req.GuestID, req.IDJoke, req.Jenis)
	if err != nil {
		return err
	}
	if exists {
		return ErrDuplicateInteraction
	}

	return s.interactionRepo.CreateInteraction(ctx, req.IDJoke, req.GuestID, req.Jenis)
}
