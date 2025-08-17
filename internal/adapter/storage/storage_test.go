package storage

import (
	"testing"

	"example.com/dau/internal/adapter/dto"
)

func TestEventsByDay_Increase(t *testing.T) {
	type fields struct {
		countByAuthor map[int]int
		usersOfTheDay map[int]map[int]struct{}
	}
	type args struct {
		event dto.EventRequest
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &EventsByDay{
				countByAuthor: tt.fields.countByAuthor,
				usersOfTheDay: tt.fields.usersOfTheDay,
			}
			e.Increase(tt.args.event)
		})
	}
}
