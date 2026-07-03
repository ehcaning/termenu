package internal

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const sep = "\t"

func ShowMenu(cfg *Config) (string, error) {
	fzfBin, err := exec.LookPath("fzf")
	if err != nil {
		return "", fmt.Errorf("fzf not found: install with 'brew install fzf'")
	}
	if _, err := exec.LookPath("bat"); err != nil {
		return "", fmt.Errorf("bat not found: install with 'brew install bat'")
	}

	preview := "echo {3} | bat -l bash --color=always --paging=never"
	args := []string{
		"--delimiter", sep,
		"--with-nth", "1,2",
		"--preview", preview,
		"--height", "60%",
		"--border",
		"--header", "Select a command (enter=run, esc=cancel)",
	}

	cmd := exec.Command(fzfBin, args...)
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("stdin pipe: %w", err)
	}

	for _, c := range cfg.Commands {
		line := fmt.Sprintf("%s%s%s%s%s\n", c.Name, sep, c.Description, sep, c.Command)
		stdin.Write([]byte(line))
	}
	stdin.Close()

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 130 {
			return "", nil
		}
		return "", fmt.Errorf("fzf: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	if !scanner.Scan() {
		return "", nil
	}
	fields := strings.Split(scanner.Text(), sep)
	if len(fields) < 3 {
		return "", nil
	}
	return strings.TrimSpace(fields[2]), nil
}