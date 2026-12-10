package harness

import "encoding/json"

type Tool interface {
	Name() string
	Description() json.RawMessage
	Execute(json.RawMessage) error
}
