package events

type Service interface {
	CreateEvent(rctx request.CTX, event *model.Event) (*model.Event, error)
	GetEvent(eventID string) (*model.Event, error)
}
