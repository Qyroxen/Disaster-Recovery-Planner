package main

import (
	"fmt"
	"os"
	"strconv"
)

type Backup struct {
	Location string
	RPO      int
	RTO      int
	Cost     float64
}

func main() {
	backups := []Backup{
		{"Local SSD", 0, 5, 100},
		{"S3 Standard", 24, 60, 50},
		{"S3 Cross-Region", 1, 30, 120},
		{"Glacier", 1440, 480, 10},
	}
	rpoTarget := 60
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil {
			rpoTarget = v
		}
	}
	fmt.Printf("Disaster Recovery Planner\n")
	fmt.Printf("RPO Target: %d minutes\n\n", rpoTarget)
	fmt.Printf("  %-20s %-8s %-8s %-10s\n", "Location", "RPO", "RTO", "Cost/mo")
	fmt.Printf("  %-20s %-8s %-8s %-10s\n", "--------", "---", "---", "-------")
	for _, b := range backups {
		status := "OK"
		if b.RPO > rpoTarget {
			status = "EXCEEDS RPO"
		}
		fmt.Printf("  %-20s %-8dm %-8dm $%-9.0f [%s]\n", b.Location, b.RPO, b.RTO, b.Cost, status)
	}
}