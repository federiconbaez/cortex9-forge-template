// Package app orchestrates the domain through ports. It knows no adapter.
package app

import (
	"errors"
	"fmt"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

// MaxIDAttempts bounds how often Issue retries after an id collision.
const MaxIDAttempts = 3

// Service is the application service.
type Service struct {
	repo  domain.TicketRepository
	clock domain.Clock
	rand  domain.Rand
}

// NewService wires the ports.
func NewService(repo domain.TicketRepository, clock domain.Clock, rnd domain.Rand) *Service {
	return &Service{repo: repo, clock: clock, rand: rnd}
}

// Issue creates and stores a ticket for owner valid for ttlSeconds.
func (s *Service) Issue(owner string, ttlSeconds int64) (domain.Ticket, error) {
	for attempt := 0; attempt < MaxIDAttempts; attempt++ {
		t, err := domain.Issue(domain.NewTicketID(s.rand), owner, s.clock.Now(), ttlSeconds)
		if err != nil {
			return domain.Ticket{}, err
		}
		err = s.repo.Create(t)
		if err == nil {
			return t, nil
		}
		if !errors.Is(err, domain.ErrDuplicateID) {
			return domain.Ticket{}, fmt.Errorf("issue: %w", err)
		}
	}
	return domain.Ticket{}, fmt.Errorf("issue: %w after %d attempts", domain.ErrDuplicateID, MaxIDAttempts)
}

// Redeem redeems the ticket with the given id exactly once.
func (s *Service) Redeem(id string) (domain.Ticket, error) {
	tid, err := domain.ParseTicketID(id)
	if err != nil {
		return domain.Ticket{}, err
	}
	t, err := s.repo.Get(tid)
	if err != nil {
		return domain.Ticket{}, err
	}
	redeemed, err := t.Redeem(s.clock.Now())
	if err != nil {
		return domain.Ticket{}, err
	}
	if err := s.repo.Update(redeemed); err != nil {
		return domain.Ticket{}, fmt.Errorf("redeem: %w", err)
	}
	return redeemed, nil
}

// Get returns a stored ticket.
func (s *Service) Get(id string) (domain.Ticket, error) {
	tid, err := domain.ParseTicketID(id)
	if err != nil {
		return domain.Ticket{}, err
	}
	return s.repo.Get(tid)
}
