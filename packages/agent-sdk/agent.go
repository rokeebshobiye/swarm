package agentsdk

// Agent is implemented by all platform agents.
type Agent interface {
	Run(Context) error
}
