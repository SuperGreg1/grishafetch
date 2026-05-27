package parsers

import (
	"fmt"
	"os"
	"strings"
)

func ParseUsername() {
	nameFile, err := os.ReadFile("/etc/passwd")
	if err != nil {
		fmt.Println("[OPEN NAMEFILE ERROR]")
	}
	nameStringSlice := strings.Split(string(nameFile), "\n")
	Username = strings.Split(nameStringSlice[49], ":")[0]
}
