package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const PATH = `SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run`
const KEY_NAME = "TempCleaner"

func autostartEntry() error {
	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		PATH,
		registry.SET_VALUE,
	)

	if err != nil {
		return err
	}
	defer key.Close()

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue(KEY_NAME, exe)
}

func removeAutostartEntry() error {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		PATH,
		registry.SET_VALUE,
	)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.DeleteValue(KEY_NAME)
}

func autostartExist() bool {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		PATH,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer key.Close()

	exe, _, err := key.GetStringValue(KEY_NAME)
	if err != nil {
		return false
	}
	return exe == os.Args[0]
}

func cleanTemp() {
	tmp := os.TempDir()
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, entry := range entries {
		path := filepath.Join(tmp, entry.Name())
		_ = os.RemoveAll(path)
	}
}

func autostart() {
	if autostartExist() {
		println("TempCleaner entry already exists in autostart")
		return
	}
	err := autostartEntry()
	if err != nil {
		return
	}
	println("TempCleaner entry added to autostart")
}

func removeAutostart() {
	err := removeAutostartEntry()
	if err != nil {
		return
	}
	println("TempCleaner entry removed from autostart")
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		cleanTemp()
		os.Exit(0)
	}

	switch args[0] {
	case "autostart":
		autostart()
	case "remove":
		removeAutostart()
	}

}
