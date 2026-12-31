package state

import (
	"testing"

	"github.com/mqtt-home/hue2mqtt/hue"
)

func TestSceneSetTopicNeedsConfiguredName(t *testing.T) {
	Init(map[string]string{"s-1": "silvester-eg"})
	SetBaseTopic("hue")
	for _, id := range []string{"s-1", "s-2"} {
		mgr.addTypedResource(hue.Resource{Type: "scene", ID: id, Metadata: &hue.Metadata{Name: "Silvester"}})
	}

	if r := GetResourceByTopic("hue/scene/silvester-eg/set"); r == nil || r.ID != "s-1" {
		t.Errorf("named scene not found: %v", r)
	}
	if r := GetResourceByTopic("hue/scene/silvester/set"); r != nil {
		t.Errorf("scene without a configured name must not be settable, got %s", r.ID)
	}
}
