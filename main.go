package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	inFile, _ := os.Open("Note.txt")
	defer inFile.Close()

	outFile, _ := os.Create("README.md")
	defer outFile.Close()

	scanner := bufio.NewScanner(inFile)
	writer := bufio.NewWriter(outFile)

	var section string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "Project Name:") {
			title := strings.TrimPrefix(line, "Project Name:")
			fmt.Fprintf(writer, "# %s\n\n", strings.TrimSpace(title))
			continue
		}

		if strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			fmt.Fprintf(writer, "## %s\n", section)
			continue
		}

		if section == "Features" {
			fmt.Fprintf(writer, "- %s\n", line)
			continue
		}

		if section == "Usage" || section == "Installation" {
			fmt.Fprintln(writer, "```bash")
			fmt.Fprintln(writer, line)
			fmt.Fprintln(writer, "```")
			continue
		}

		fmt.Fprintln(writer, line)
	}

	writer.Flush()
	fmt.Println("✅ README.md generated successfully")
}
