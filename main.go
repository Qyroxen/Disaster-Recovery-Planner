package main

import (
	"fmt"
	"os"
)

// disaster_recovery_planner - Plan disaster recovery
func disaster_recovery_planner(path string) {
	fmt.Println("========================================")
	fmt.Println("  Disaster-Recovery-Planner")
	fmt.Println("  Plan disaster recovery")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	disaster_recovery_planner(path)
}
