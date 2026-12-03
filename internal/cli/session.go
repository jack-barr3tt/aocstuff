package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"golang.org/x/term"
)

const sessionKey = "AOC_SESSION"

var readSecret = func(in *os.File) ([]byte, error) {
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return nil, errNotTerminal
	}
	return term.ReadPassword(fd)
}

func sessionPath(home string) string {
	return filepath.Join(home, ".config", "aocstuff", ".env")
}

func (rt app) loadSession() (string, error) {
	env, err := godotenv.Read(sessionPath(rt.home))
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return env[sessionKey], nil
}

func (rt app) saveSession(secret string) error {
	path := sessionPath(rt.home)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := godotenv.Write(map[string]string{sessionKey: secret}, path); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func (rt app) clearSession() error {
	err := os.Remove(sessionPath(rt.home))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (rt app) promptAndSave() (string, error) {
	secret, err := promptSession(rt.stdin, rt.stderr)
	if err != nil {
		return "", err
	}
	if err := rt.saveSession(secret); err != nil {
		return "", err
	}
	return secret, nil
}

func promptSession(in *os.File, stderr io.Writer) (string, error) {
	if in == nil {
		return "", errNotTerminal
	}
	fmt.Fprint(stderr, "session cookie: ")
	buf, err := readSecret(in)
	fmt.Fprintln(stderr)
	if err != nil {
		return "", err
	}
	secret := strings.TrimSpace(string(buf))
	if secret == "" {
		return "", fmt.Errorf("session cookie is empty")
	}
	return secret, nil
}
