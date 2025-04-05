package utils

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/redemption-framework/backend/internal/service/logger"

	"github.com/google/uuid"
)

var log = logger.Logger

func UuidGenerate() (string, error) {
	uuid, err := uuid.NewRandom() // v4
	if err != nil {
		return "", err
	}
	return uuid.String(), nil
}

// return kill
func KillProcessPIDByFindCommand(ctx context.Context, command string) (int, error) {
	command = fmt.Sprintf("ps aux | grep '%s' | awk '{print $2}'", command)
	cmd := exec.Command("bash", "-c", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, err
	}
	pidList := strings.Split(string(output), "\n")
	if len(pidList) <= 3 {
		return 0, nil
	}
	pidList = pidList[:len(pidList)-3]
	for _, pid := range pidList {
		killCmd := exec.Command("kill", pid) // Kill the process with the given PID
		if err := killCmd.Run(); err != nil {
			return 0, errors.New("kill process error")
		}
	}
	log(ctx).WithField("pidList", pidList).Info("kill process success")
	return len(pidList), nil
}
