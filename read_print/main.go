package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/fatih/color"
)

func main() {

	//	argUno := os.Args[0]
	//	fmt.Println(argUno)
	//	fmt.Println("hello ")
	if len(os.Args) < 2 {
		fmt.Println("usage<args>: pass file as args")
	}

	file := os.Args[1]
	keywords := []string{"a", "an", "the"}

	escaped := make([]string, len(keywords))
	for i, k := range keywords {
		escaped[i] = regexp.QuoteMeta(k)
	}
	pattern := `\b(` + strings.Join(escaped, "|") + `)\b`
	re := regexp.MustCompile(pattern)

	fileContent, err := os.Open(file)
	if err != nil {
		fmt.Println("somethig went wrong", err)
		return
	}
	defer fileContent.Close()

	highlight := color.New(color.FgRed, color.Bold).SprintFunc()

	scanner := bufio.NewScanner(fileContent)
	for scanner.Scan() {
		line := scanner.Text()
		if re.MatchString(line) {
			coloredLine := re.ReplaceAllStringFunc(line, func(match string) string {
				return highlight(match)
			})

			fmt.Println(coloredLine)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("error reading file:", err)
	}

	//	fmt.Println(string(fileContent))

}
