package hub

import (
	"net/http"
	"testing"
)

func TestPersonaSessionFilterIsHandedToEveryManager(t *testing.T) {
	h := newTestHub(t)
	h.store = &settingsStore{vals: map[string][]byte{}}
	routes := h.routes()
	const path = "/api/v1/machines/persona-session-filter"
	if code, body := call(t, routes, "GET", path, h.cfg.Token, ""); code != http.StatusOK || body["configured"] != false || body["on"] != false {
		t.Fatalf("unset filter = %d %v", code, body)
	}
	if code, _ := call(t, routes, "PUT", path, h.cfg.Token, `{}`); code != http.StatusBadRequest {
		t.Fatalf("missing on = %d", code)
	}
	for _, choice := range []struct {
		json string
		on   bool
	}{{`{"on":true}`, true}, {`{"on":false}`, false}} {
		if code, body := call(t, routes, "PUT", path, h.cfg.Token, choice.json); code != http.StatusOK || body["configured"] != true || body["on"] != choice.on {
			t.Fatalf("save filter = %d %v", code, body)
		}
		for _, id := range []string{devicesOwner, "m-secondary"} {
			value := h.devicesConfigFor(id).PersonaSessionFilter
			if value == nil || *value != choice.on {
				t.Errorf("manager %s filter = %v, want %t", id, value, choice.on)
			}
		}
	}
}
