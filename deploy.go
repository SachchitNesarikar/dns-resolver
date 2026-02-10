package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	binary := "bulkdns"
	absPath, err := filepath.Abs(binary)
	if err != nil {
		fmt.Printf("error: cannot get absolute path: %v\n", err)
		os.Exit(1)
	}

	target := "/usr/local/bin/" + binary
	fmt.Printf("Deploying %s -> %s\n", absPath, target)

	cmd := exec.Command("sudo", "cp", absPath, target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("error: deployment failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Deployment successful!")
}
