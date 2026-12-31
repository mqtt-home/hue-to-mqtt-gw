package hue

import (
	"io"
	"net/http"
	"testing"

	"github.com/mqtt-home/hue2mqtt/config"
)

func TestRecallScene(t *testing.T) {
	var method, path, body string
	server, cleanup := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		method, path, body = r.Method, r.URL.Path, string(b)
	})
	defer cleanup()
	InitClient(config.HueConfig{Protocol: "https", APIKey: "key"})
	baseURL = server.URL + "/clip/v2"
	client = server.Client()

	if err := RecallScene(Resource{Type: "scene", ID: "s-1"}); err != nil {
		t.Fatal(err)
	}
	if method != "PUT" || path != "/clip/v2/resource/scene/s-1" || body != `{"recall":{"action":"active"}}` {
		t.Errorf("unexpected request: %s %s %s", method, path, body)
	}
}
