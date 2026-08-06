package agentsdk

// Memory stores and retrieves agent context.
type Memory interface {
	Get(key string) (any, bool)
	Set(key string, value any) error
}
