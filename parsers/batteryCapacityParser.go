package parsers

import (
	"fmt"
	"os"
	"strings"
)

func ParseBatteryCapacity() {
	batteryCapacityFile, err := os.ReadFile("/sys/class/power_supply/BAT1/capacity")
	if err != nil {
		fmt.Println("[OPEN BATTERYCAPACITYFILE ERROR]")
	}

	BatteryCapacity = strings.TrimSpace(string(batteryCapacityFile)) + "%"
}
