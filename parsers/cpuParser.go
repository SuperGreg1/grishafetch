package parsers

import (
	"fmt"
	"os"
	"strings"
)

func ParseCpu() {
	cpuFile, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		fmt.Println("[OPEN CPUFILE ERROR]")
	}
	CpuName = strings.Split(string(cpuFile), "\n")[4][13:]
}
