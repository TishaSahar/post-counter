package date

import "time"

type ServiceImpl struct {
	current time.Time
}

func (s *ServiceImpl) Today() time.Time {
	return s.current.Truncate(24 * time.Hour)
}

func NewService() *ServiceImpl {
	return &ServiceImpl{
		current: time.Now(),
	}
}
