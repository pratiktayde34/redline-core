package docker

import (
	"fmt"
	"os"
	"path/filepath"
)

// ProvisionVolume creates the physical host directory for a persistent volume
// before it gets mounted into a container.
func ProvisionVolume(dataDir, projectID, volumeName string) (string, error) {
	// Construct host path: <dataDir>/volumes/<project_id>/<volume_name>
	hostPath := filepath.Join(dataDir, "volumes", projectID, volumeName)

	// Ensure the directory exists with correct permissions (0755)
	if err := os.MkdirAll(hostPath, 0755); err != nil {
		return "", fmt.Errorf("failed to provision volume directory %s: %w", hostPath, err)
	}

	return hostPath, nil
}
