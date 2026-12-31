package command

import (
	"testing"

	"github.com/mqtt-home/hue2mqtt/hue"
)

func TestPutSceneRejectsOtherPayloads(t *testing.T) {
	scene := &hue.Resource{Type: "scene", ID: "s-1"}
	for _, payload := range []string{`{invalid`, `{}`, `{"state":"ON"}`} {
		if err := PutMessage(scene, []byte(payload)); err == nil {
			t.Errorf("expected an error for %s", payload)
		}
	}
}
