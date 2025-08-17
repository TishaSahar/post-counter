package storage

import (
	"sync"

	"example.com/dau/internal/adapter/dto"
)

type EventsByDay struct {
	countByAuthor map[int]int
	usersOfTheDay map[int]map[int]struct{}
	mu            sync.RWMutex
}

func NewEventsByDay() *EventsByDay {
	return &EventsByDay{
		countByAuthor: make(map[int]int),
		usersOfTheDay: make(map[int]map[int]struct{}),
		mu:            sync.RWMutex{},
	}
}

func (e *EventsByDay) Increase(event dto.EventRequest) {
	authorMap, ok := e.usersOfTheDay[event.AuthorID]
	if ok {
		if _, containsUser := authorMap[event.UserID]; containsUser {
			return
		}
		authorMap[event.UserID] = struct{}{}
		e.countByAuthor[event.AuthorID] += 1
		return
	}

	e.usersOfTheDay[event.AuthorID] = map[int]struct{}{
		event.UserID: struct{}{},
	}
	e.countByAuthor[event.AuthorID] += 1
}

func (e *EventsByDay) GetCountByAuthorID(authorID int) int {
	return e.countByAuthor[authorID]
}
