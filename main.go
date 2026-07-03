package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ehcaning/termenu/internal"
)

func main() {
	log.SetFlags(0)

	sub := ""
	if len(os.Args) > 1 {
		sub = os.Args[1]
	}

	switch sub {
	case "init":
		path, err := internal.DefaultConfigPath()
		if err != nil {
			log.Fatal(err)
		}
		if err := internal.InitConfig(path); err != nil {
			log.Fatalf("init: %v", err)
		}
		fmt.Printf("Created config: %s\n", path)
		fmt.Println("Edit it to add your commands, then run 'termenu' to open the menu.")

	case "install":
		if err := internal.CheckDependencies(); err != nil {
			log.Fatal(err)
		}
		if err := internal.Install(); err != nil {
			log.Fatalf("install: %v", err)
		}

	case "select", "":
		if err := internal.CheckDependencies(); err != nil {
			log.Fatal(err)
		}
		configPath, err := internal.DefaultConfigPath()
		if err != nil {
			log.Fatal(err)
		}
		cfg, err := internal.LoadConfig(configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
			fmt.Fprintln(os.Stderr, "Run 'termenu init' to create a default config.")
			os.Exit(1)
		}
		cmd, err := internal.ShowMenu(cfg)
		if err != nil {
			log.Fatal(err)
		}
		if cmd != "" {
			fmt.Print(cmd)
		}

	default:
		log.Fatalf("Usage: termenu [init|install|select]\n"+
			"  termenu        Open the command menu\n"+
			"  termenu init   Create default config at ~/.config/termenu/config.yml\n"+
			"  termenu install Install shell hooks and keybinding (Option+Q)")
	}
}
