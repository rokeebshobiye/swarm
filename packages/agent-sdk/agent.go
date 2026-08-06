package agentsdk

import "context"

// Agent is implemented by all platform agents.
type Agent interface {
	Name() string
	Capabilities() []string
	Execute(context.Context, Task) (Result, error)
}
