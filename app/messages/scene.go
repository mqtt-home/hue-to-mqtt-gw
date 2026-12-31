package messages

// SceneMessage is the set command of a scene. The only action is "recall".
type SceneMessage struct {
	Action string `json:"action"`
}
