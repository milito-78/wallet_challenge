package pkg

import (
	"os"
)

func GetEnvFileName(runEnv string) string {
	env := ".env"

	if runEnv == "" {
		return env
	}

	runEnv = env + "." + runEnv
	// Check if the file exists
	if _, err := os.Stat(runEnv); err == nil {
		return runEnv
	}
	return env
}
