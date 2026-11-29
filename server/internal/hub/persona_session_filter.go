package hub

import (
	"context"
	"net/http"

	"github.com/nwverse/persona/server/internal/i18n"
)

const personaSessionFilterKey = "agents.persona_started_sessions_only"

func (h *Hub) personaSessionFilter(ctx context.Context) (*bool, error) {
	if h.store == nil {
		return nil, nil
	}
	var on bool
	found, err := h.store.Setting(ctx, personaSessionFilterKey, &on)
	if !found || err != nil {
		return nil, err
	}
	return &on, nil
}

type personaSessionFilterState struct {
	On         bool `json:"on"`
	Configured bool `json:"configured"`
}

func (h *Hub) personaSessionFilterRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/v1/machines/persona-session-filter", h.getPersonaSessionFilter)
	api.HandleFunc("PUT /api/v1/machines/persona-session-filter", h.putPersonaSessionFilter)
}

func (h *Hub) getPersonaSessionFilter(w http.ResponseWriter, r *http.Request) {
	on, err := h.personaSessionFilter(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, i18n.Err("http-status.internal"))
		return
	}
	writeJSON(w, personaSessionFilterState{On: on != nil && *on, Configured: on != nil})
}

func (h *Hub) putPersonaSessionFilter(w http.ResponseWriter, r *http.Request) {
	if principalOf(r.Context()).Role != roleFull {
		writeErr(w, http.StatusForbidden, i18n.Err("devices-api.persona_session_filter_read_only"))
		return
	}
	var in struct {
		On *bool `json:"on"`
	}
	if err := decodeJSONBody(w, r, &in, 4<<10); err != nil || in.On == nil {
		writeBodyErr(w, err, i18n.Err("devices-api.need_on"))
		return
	}
	if h.store == nil {
		writeErr(w, http.StatusServiceUnavailable, i18n.Err("devices-api.no_store"))
		return
	}
	if err := h.store.PutSetting(r.Context(), personaSessionFilterKey, *in.On); err != nil {
		writeErr(w, http.StatusInternalServerError, i18n.Err("http-status.internal"))
		return
	}
	h.devicesConfigChanged()
	h.broadcast(map[string]any{"type": "persona_session_filter"})
	writeJSON(w, personaSessionFilterState{On: *in.On, Configured: true})
}
