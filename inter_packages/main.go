package main

import (
	"fmt"
	logger "inter_packages/logger"
	operativesystem "inter_packages/operative_system"
	times "inter_packages/time"
)

func main() {
	times.TimeFunc()
	fmt.Println()
	operativesystem.OperatingSystem()
	logger.PrintLogs()
}
