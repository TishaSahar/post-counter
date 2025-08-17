package dau

import (
	"context"
	"time"

	"example.com/dau/internal/adapter/dto"
	"example.com/dau/internal/adapter/storage"
	"example.com/dau/internal/date"
)

type Service struct {
	date    date.Service
	storage storage.EventsByDay
}

func (s *Service) Event(ctx context.Context, request *dto.EventRequest) error {
	if s.date.Today() != time.Now().Truncate(time.Hour*24) {
		s.storage = *storage.NewEventsByDay()
		s.date = date.NewService()
	}
	s.storage.Increase(*request)
	return nil
}

func (s *Service) Dau(ctx context.Context, authorsList []int) (uniqueUsersCount []int, err error) {
	if s.date.Today() != time.Now().Truncate(time.Hour*24) {
		s.storage = *storage.NewEventsByDay()
		s.date = date.NewService()
	}

	res := make([]int, len(authorsList))
	for i, v := range authorsList {
		res[i] = s.storage.GetCountByAuthorID(v)
	}

	return res, nil
}

func NewService(date date.Service) *Service {
	return &Service{
		date:    date,
		storage: *storage.NewEventsByDay(),
	}
}
