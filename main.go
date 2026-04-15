package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("sshpass - SSH password automation")
		fmt.Println("Usage: sshpass <password> <command...>")
		fmt.Println("Example: sshpass mypass ssh user@host")
		os.Exit(1)
	}
	
	password := os.Args[1]
	cmd := os.Args[2:]
	
	if len(cmd) == 0 {
		fmt.Println("❌ Command required")
		os.Exit(1)
	}
	
	env := os.Environ()
	newEnv := append(env, fmt.Sprintf("SSH_PASSWORD=%s", password))
	
	execCmd := exec.Command(cmd[0], cmd[1:]...)
	execCmd.Env = newEnv
	execCmd.Stdin = os.Stdin
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	
	err := execCmd.Run()
	if err != nil {
		os.Exit(1)
	}
}
