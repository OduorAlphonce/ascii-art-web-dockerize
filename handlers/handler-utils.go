package handlers

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"strings"

	"ascii-art-web/utils"
)

func GetAsciiArt(banner string, input string) string {
	if input == `\n` {
		return "\n"
	}

	if input == "" {
		return ""
	}

	input = strings.ReplaceAll(input, `\n`, "\n")

	// 1. Open the file
	path := filepath.Join("banners", banner+".txt")
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("impossible to open file: %s", err)
	}

	// 2. Defer closing the file until the main function returns
	defer file.Close()

	// 3. Create a new scanner object for the file
	scanner := bufio.NewScanner(file)

	// 4. Create mapping for {[rune] : ascii_string_layers_slice } as map[rune][]string
	bannerMap := utils.GetBannerMapping(scanner)

	// 5. Check for errors that occurred during scanning (EOF is not an error)
	if err := scanner.Err(); err != nil {
		log.Fatalf("scanner encountered an error : %s", err)
	}

	// 6. Split input using \n but still retain the \n
	sSlice := utils.SplitStrByNewLines(input)

	// 7. Get result string from each of those split strings
	resStr := utils.GetResultAscii(sSlice, bannerMap)

	return resStr
}
