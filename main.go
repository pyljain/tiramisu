package main

import (
	"fmt"
	"os"
	"tiramisu/pkg/config"
	"tiramisu/pkg/server"
)

func main() {
	configPath := os.Args[1]

	if configPath == "" {
		fmt.Printf("You must pass in a config path\n")
		os.Exit(1)
	}
	_, err := os.Stat(configPath)

	if os.IsNotExist(err) {
		fmt.Printf("File does not exist\n")
		os.Exit(1)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Printf("Error loading config: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Config: %+v\n", cfg)

	svr := server.NewServer(cfg)
	err = svr.Start()
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
		os.Exit(1)
	}
}
