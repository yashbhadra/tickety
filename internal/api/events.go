package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yashbhadra/tickety/internal/api"
	"github.com/yashbhadra/tickety/server/tickety/app/model"
)

func (h *api.HTTPServer) createEvent(w http.ResponseWriter, r *http.Request) {
	var event model.Event
	if jsonErr := json.NewDecoder(r.Body).Decode(&event); jsonErr != nil {
		//c.SetInvalidParamWithErr("event", jsonErr)
		return
	}

	eventID := r.URL.Query().Get("eventID")

	revent, err := h.eventService.CreateEvent(eventID)
	if err != nil {
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(revent); err != nil {
		fmt.Println("Error while writing response")
	}
}

func (h *api.HTTPServer) getEvents(w http.ResponseWriter, r *http.Request) {

	team, err := h.eventService.GetEvent(EventId)
	if err != nil {
		c.Err = err
		return
	}

	if err := json.NewEncoder(w).Encode(team); err != nil {
		c.Logger.Warn("Error while writing response", err)
	}
}
