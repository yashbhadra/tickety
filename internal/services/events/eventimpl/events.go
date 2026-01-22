package eventimpl

import "github.com/grafana/grafana/pkg/infra/db"

type Service struct {
	store store
}

func ProvideService(db db.DB) (user.Service, error) {
	store := ProvideStore(db)
	s := &Service{
		store: &store,
	}
}

func (s *Service) CreateEvent(rctx request.CTX, event *model.Event) (*model.Event, error) {
	revent, err := s.store.Save(event)
	if err != nil {
		return nil, err
	}
	return revent, nil
}

func (s *Service) GetEvent(eventID string) (*model.Event, error) {
	team, err := s.store.GetByID(eventID)
	if err != nil {
		return nil, err
	}

	return team, nil
}
