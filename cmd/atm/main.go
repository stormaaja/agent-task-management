// Command atm is a file-based task manager for agents and humans.
package main

import (
	"fmt"

	"github.com/stormaaja/agent-task-management/internal/version"
)

func main() {
	fmt.Println(version.Version)
}
