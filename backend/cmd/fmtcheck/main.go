package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func checkFormatting(target string, out io.Writer) error {
	cmd := exec.Command("gofmt", "-l", target)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gofmt failed: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	unformatted := strings.TrimSpace(stdout.String())
	if unformatted != "" {
		fmt.Fprintf(out, "Unformatted Go files found (run 'gofmt -w .'):\n%s\n", unformatted)
		return fmt.Errorf("unformatted files detected")
	}
	return nil
}

func main() {
	if err := checkFormatting(".", os.Stderr); err != nil {
		os.Exit(1)
	}
	fmt.Println("Format check passed: all Go files are properly formatted.")
}
