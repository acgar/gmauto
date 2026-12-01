package fs

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func AreDirs(paths []string) bool {
	for _, path := range paths {
		if !IsDir(path) {
			return false
		}
	}
	return true
}

func Ask(question string) bool {
	fmt.Printf("%s [y/n]: ", question)

	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))

	return len(answer) > 0 && answer[:1] == "y"
}
