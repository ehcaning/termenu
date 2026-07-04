package internal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Shell string

const (
	Fish Shell = "fish"
	Zsh  Shell = "zsh"
	Bash Shell = "bash"
	Nu   Shell = "nu"
)

func DetectShell() Shell {
	shellPath := os.Getenv("SHELL")
	switch {
	case strings.Contains(shellPath, "fish"):
		return Fish
	case strings.Contains(shellPath, "nu"):
		return Nu
	case strings.Contains(shellPath, "zsh"):
		return Zsh
	default:
		return Bash
	}
}

func (s Shell) HookLines(binPath string) string {
	switch s {
	case Fish:
		return fmt.Sprintf(`function termenu
    set cmd (%s select)
    if test -n "$cmd"
        eval $cmd
    end
end
bind \eq termenu`, binPath)
	case Zsh:
		return fmt.Sprintf(`termenu() {
    local cmd
    cmd="$(%s select)" && [[ -n "$cmd" ]] && eval "$cmd"
}
zle -N termenu termenu
bindkey '^[q' termenu`, binPath)
	case Bash:
		return fmt.Sprintf(`termenu() {
    local cmd
    cmd="$(%s select)" && [[ -n "$cmd" ]] && eval "$cmd"
}
bind '"\eq":"termenu\n"'`, binPath)
	case Nu:
		return fmt.Sprintf(`def --wrapped termenu [...args] {
    let cmd = (%s select ...$args | str trim)
    if $cmd != "" {
        nu -c $cmd
    }
}
$env.config.keybindings ++= [
    {
        modifier: "alt"
        keycode: "q"
        mode: "emacs"
        event: { send: executehostcommand cmd: "termenu" }
    }
]`, binPath)
	}
	return ""
}

// KeyLabel returns human-readable key name for the shell.
func (s Shell) KeyLabel() string {
	switch s {
	case Fish:
		return "Alt+Q"
	case Zsh:
		return "Alt+Q"
	case Bash:
		return "Alt+Q"
	case Nu:
		return "Alt+Q"
	}
	return "Alt+Q"
}

func (s Shell) ConfigFiles() []string {
	home, _ := os.UserHomeDir()
	switch s {
	case Fish:
		conf := filepath.Join(home, ".config", "fish", "config.fish")
		keybind := filepath.Join(home, ".config", "fish", "conf.d", "termenu.fish")
		return []string{conf, keybind}
	case Zsh:
		return []string{filepath.Join(home, ".zshrc")}
	case Bash:
		return []string{filepath.Join(home, ".bashrc"), filepath.Join(home, ".bash_profile")}
	case Nu:
		return []string{filepath.Join(home, ".config", "nushell", "env.nu")}
	}
	return nil
}

func InstallShell(shell Shell, binPath string) error {
	hooks := shell.HookLines(binPath)
	files := shell.ConfigFiles()
	if len(files) == 0 {
		return fmt.Errorf("no config files for shell: %s", shell)
	}

	target := files[0]
	if len(files) > 1 && shell == Fish {
		os.MkdirAll(filepath.Dir(files[1]), 0755)
		target = files[1]
	}

	f, err := os.OpenFile(target, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open %s: %w", target, err)
	}
	defer f.Close()

	header := fmt.Sprintf("\n# termenu: quick command menu\n%s\n", hooks)
	if _, err := f.WriteString(header); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	return nil
}

func BinPath() string {
	bin, err := os.Executable()
	if err == nil {
		return bin
	}
	return "termenu"
}

func Install() error {
	shell := DetectShell()
	bin := BinPath()
	fmt.Printf("Detected shell: %s\n", shell)
	fmt.Printf("Binary path: %s\n", bin)
	fmt.Println("Keybinding: Alt+Q (Option+Q on macOS)")
	fmt.Println("NOTE: Terminal must map Option key to Meta (iTerm2: Profiles > Keys > Left Opt acts as +Esc)")
	if err := InstallShell(shell, bin); err != nil {
		return fmt.Errorf("install shell hooks: %w", err)
	}
	fmt.Printf("Installed termenu hooks for %s\n", shell)
	fmt.Println("Restart your shell or source config to activate.")
	fmt.Println("Press Alt+Q or type 'termenu' to open the menu.")
	return nil
}

func CheckDependencies() error {
	for _, bin := range []string{"fzf", "bat"} {
		if _, err := exec.LookPath(bin); err != nil {
			return fmt.Errorf("%s not found: install via 'brew install %s' or package manager", bin, bin)
		}
	}
	return nil
}