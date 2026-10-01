package ascii

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// banners holds the in-memory cache of parsed banner lines keyed by banner name.
var banners = make(map[string][]string)

// ErrBannerNotFound is returned when a requested banner style does not exist.
var ErrBannerNotFound = errors.New("banner not found")

// InitBanners preloads and caches all supported banner files into memory.
// It returns an error if any standard banner file fails to load.
func InitBanners(bannerDir string) error {
	bannersName := []string{"standard", "shadow", "thinkertoy"}
	for _, name := range bannersName {
		path := filepath.Join(bannerDir, name+".txt")
		fileData, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to load banner file %s: %w", name, err)
		}
		normalizedFileData := strings.ReplaceAll(string(fileData), "\r\n", "\n")
		banners[name] = strings.Split(normalizedFileData, "\n")

	}
	return nil
}

// GenerateAscii Generates the required Ascii Art.
// It takes the name of the banner file and the input string and returns the result and an error.
func GenerateAscii(bannerFile, inputString string) (string, error) {
	bannerFile = strings.ToLower(bannerFile)
	fileData, ok := banners[bannerFile]
	if !ok {
		return "", fmt.Errorf("%w: invalid banner style %q", ErrBannerNotFound, bannerFile)
	}
	err := ValidateInput(inputString)
	if err != nil {
		return "", err
	}
	return getAscii(inputString, fileData), nil
}

func ValidateInput(s string) error {
	for _, r := range s {
		if (r < 32 || r > 126) && r != '\n' && r != '\r' {
			return fmt.Errorf("input contains unsupported character: %q", r)
		}
	}
	return nil
}

// getAscii returns the ascii from the file.
// It takes the input string and the file data then returns the file data and an error.
func getAscii(input string, fileData []string) string {
	var result strings.Builder
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\\n", "\n")
	inputAsASlice := strings.Split(input, "\n")

	if isOnlyNewlines(inputAsASlice) {
		for i := 0; i < len(inputAsASlice)-1; i++ {
			result.WriteByte('\n')
		}
		return result.String()
	}

	for _, word := range inputAsASlice {
		if word == "" {
			result.WriteByte('\n')
			continue
		}
		for row := 1; row <= 8; row++ { // Hello
			for _, char := range word {

				line := int(char-32)*9 + row
				if line < len(fileData) {
					result.WriteString(fileData[line])
				}
			}
			result.WriteByte('\n')
		}
	}
	return result.String()
}

func isOnlyNewlines(inputAsAslice []string) bool {
	for _, a := range inputAsAslice {
		if a != "" {
			return false
		}
	}
	return true
}
