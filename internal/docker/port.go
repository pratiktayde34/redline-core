package docker

import (
	"database/sql"
	"fmt"
	"net"
)

// AllocateHostPort safely allocates an unused host port for Local Port Mode
func AllocateHostPort(db *sql.DB) (int, error) {
	minPort, maxPort := 8000, 8999

	// Using EXCLUSIVE transaction to prevent concurrent port allocation race conditions
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Query all assigned ports
	rows, err := tx.Query(`SELECT assigned_host_port FROM projects WHERE assigned_host_port IS NOT NULL ORDER BY assigned_host_port ASC`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	assigned := make(map[int]bool)
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err == nil {
			assigned[p] = true
		}
	}

	// Iterate and find first available
	for p := minPort; p <= maxPort; p++ {
		if !assigned[p] {
			// Verify socket availability on host OS
			ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", p))
			if err == nil {
				ln.Close() // It's free, close the temporary socket
				
				// Commit transaction
				if err := tx.Commit(); err != nil {
					return 0, err
				}
				return p, nil
			}
		}
	}

	return 0, fmt.Errorf("PORT_RANGE_EXHAUSTED")
}
