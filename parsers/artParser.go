package parsers

import (
	"fmt"
	"os"
	"path"
	"strings"
)

func ParseArt() {
	artFile, err := os.ReadFile(path.Join(".config", "/grishafetch2", "/ArtArchive", ArtFile))
	if err != nil {
		fmt.Println("[OPEN ARTFILE ERROR]")
	}
	ArtSlice = strings.Split(string(artFile), "\n")
}
