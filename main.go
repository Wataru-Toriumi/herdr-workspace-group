package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

const (
	source = "workspace-group"
	token  = "workspace_group"
)

func apply() error {
	address := os.Getenv("HERDR_SOCKET_PATH")
	config := os.Getenv("HERDR_PLUGIN_CONFIG_DIR")
	state := os.Getenv("HERDR_PLUGIN_STATE_DIR")
	if address == "" || config == "" || state == "" {
		return errors.New("run this command through Herdr with its socket, plugin config and state directories")
	}

	// Hooks can overlap. Plan from the current state after acquiring the session lock.
	lockName := fmt.Sprintf("%x.lock", sha256.Sum256([]byte(address)))
	lock, err := os.OpenFile(filepath.Join(state, lockName), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}

	rules, err := readRules(filepath.Join(config, "groups.toml"))
	if err != nil {
		return err
	}
	return herdrSocket(address).syncGroups(rules)
}

func main() {
	if err := apply(); err != nil {
		fmt.Fprintln(os.Stderr, source+":", err)
		os.Exit(1)
	}
}
