package parsers

import (
	"fmt"
	"os"
	"strings"
)

func ParseBatteryName() {
	batteryNameFile, err := os.ReadFile("/sys/class/power_supply/BAT1/model_name")
	if err != nil {
		fmt.Println("[OPEN BATTERYNAMEFILE ERROR]")
	}

	BatteryName = strings.TrimSpace(string(batteryNameFile))
}
