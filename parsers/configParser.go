package parsers

import (
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
)

func ParseConfig() {
	configFile, err := os.ReadFile(path.Join(".config", "/grishafetch2", "settings.txt"))
	if err != nil {
		fmt.Println("[OPEN CONFIGFILE ERROR]")
	}
	InputCooldown, err = strconv.Atoi(strings.Split(string(configFile), "\n")[4])
	ArtFile = strings.Split(string(configFile), "\n")[0] + ".txt"
}
