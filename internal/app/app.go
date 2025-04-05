package app

type App interface {
	// Core
	// RegisterListener(ctx context.Context, listenerUuid string) error
	// GetAllAgent(ctx context.Context) ([]*repo.Agent, error)
	// AgentControl(ctx context.Context, agentUuid string, modulePath string, param string) (agentControlHistoryId int, err error)
	// AgentControlSync(ctx context.Context, agentUuid string, modulePath string, param string, AgentCommandPendingTimeout int, AgentCommandRunningTimeout int) (*repo.AgentControlHistory, error)
	// GetCommandResult(ctx context.Context, agentUuid string, startAgentControlHistoryId int, endAgentControlHistoryId int) ([]*repo.AgentControlHistory, error)
	// SendCommandUsingKaliImage(ctx context.Context, timeout uint, command string) (exitCode int, out string, err error)
}
