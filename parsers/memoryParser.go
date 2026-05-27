package parsers

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ParseMemory() {
	memoryFile, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		fmt.Println("[OPEN MEMORYFILE ERROR]")
	}
	ramStringSlice := strings.Split(string(memoryFile), "\n")

	totalRamInKb, _ := strconv.Atoi(strings.Split(strings.TrimSpace(strings.Split(ramStringSlice[0], ":")[1]), " ")[0])
	totalRamInGb := float64(totalRamInKb) / 1000000

	freeRamInKb, _ := strconv.Atoi(strings.Split(strings.TrimSpace(strings.Split(ramStringSlice[1], ":")[1]), " ")[0])
	freeRamInGb := float64(freeRamInKb) / 1000000

	TotalRam = strconv.FormatFloat(totalRamInGb, 'f', -1, 64) + " Gb"
	FreeRam = strconv.FormatFloat(freeRamInGb, 'f', -1, 64) + " Gb"
}
