package drawer

import (
	"fmt"
	"main/parsers"
	"time"
)

func DrawResult() {
	for i := 0; i < len(parsers.ArtSlice); i++ {
		time.Sleep(time.Duration(parsers.InputCooldown) * time.Millisecond)
		switch i {
		case 1:
			fmt.Println(parsers.ArtSlice[i] + "  [Name]\t" + parsers.Username)
		case 2:
			fmt.Println(parsers.ArtSlice[i] + "  [Time]\t" + time.Now().String()[11:19])
		case 3:
			fmt.Println(parsers.ArtSlice[i] + "  [Distro]\t" + parsers.Distro)
		case 4:
			fmt.Println(parsers.ArtSlice[i] + "  [CPU]\t\t" + parsers.CpuName)
		case 5:
			fmt.Println(parsers.ArtSlice[i] + "  [Battery]\t" + parsers.BatteryName)
		case 6:
			fmt.Println(parsers.ArtSlice[i] + "  [Battery%]\t" + parsers.BatteryCapacity)
		case 7:
			fmt.Println(parsers.ArtSlice[i] + "  [RAM total]\t" + parsers.TotalRam)
		case 8:
			fmt.Println(parsers.ArtSlice[i] + "  [RAM free]\t" + parsers.FreeRam)
		case 10:
			fmt.Println(parsers.ArtSlice[i] + "  Have a nice day ( ͡° ͜ʖ ͡°)")
		default:
			fmt.Println(parsers.ArtSlice[i])
		}
	}
}
