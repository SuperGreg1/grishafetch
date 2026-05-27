package parsers

import (
	"fmt"
	"os"
)

func ParseDistro() {
	distroFile, err := os.ReadFile("/etc/system-release")
	if err != nil {
		fmt.Println("[OPEN DISTROFILE ERROR]")
	}
	Distro = string(distroFile[:len(distroFile)-1])
}
