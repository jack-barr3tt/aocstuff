package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	errLoggedOut    = errors.New("session is not logged in")
	errNotAvailable = errors.New("puzzle input is not available")
	errNotTerminal  = errors.New("not a terminal")
)

func fetchInput(client *http.Client, baseURL string, year, day int, session string) ([]byte, error) {
	if client == nil {
		client = &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: sameHost,
		}
	}
	if baseURL == "" {
		baseURL = "https://adventofcode.com"
	}
	endpoint := fmt.Sprintf("%s/%d/day/%d/input", strings.TrimRight(baseURL, "/"), year, day)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", "session="+session)
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errNotAvailable
	}
	if resp.StatusCode != http.StatusOK && bytes.Contains(body, []byte("Please log in")) {
		return nil, errLoggedOut
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("advent of code returned %s", resp.Status)
	}
	return body, nil
}

func sameHost(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("stopped after 5 redirects")
	}
	if req.URL.Host != via[0].URL.Host {
		return errors.New("refusing to follow a redirect off advent of code")
	}
	return nil
}

func (rt app) fetchDay(day int, force bool) error {
	root, err := rt.findModuleRoot()
	if err != nil {
		return err
	}
	year := rt.year
	if year < 2015 {
		modulePath, err := readModulePath(root)
		if err != nil {
			return err
		}
		year, err = rt.puzzleYear(modulePath)
		if err != nil {
			return err
		}
	}
	path := filepath.Join(root, fmt.Sprintf("%02d", day), "input.txt")
	if !force {
		taken, err := pathExists(path)
		if err != nil {
			return fmt.Errorf("stat input: %w", err)
		}
		if taken {
			return fmt.Errorf("%s already exists; use --force to overwrite", path)
		}
	}
	body, err := rt.downloadInput(year, day)
	if err != nil {
		return fetchErr(day, err)
	}
	if err := writeFiles(root, map[string][]byte{
		filepath.Join(fmt.Sprintf("%02d", day), "input.txt"): body,
	}); err != nil {
		return err
	}
	fmt.Fprintf(rt.stdout, "wrote %s\n", path)
	return nil
}

func fetchErr(day int, err error) error {
	if errors.Is(err, errNotTerminal) {
		return errors.New("run aocstuff session in a terminal to save a session cookie")
	}
	if errors.Is(err, errNotAvailable) {
		return fmt.Errorf("day %d input is not available yet", day)
	}
	return fmt.Errorf("fetch input: %w", err)
}

func (rt app) downloadInput(year, day int) ([]byte, error) {
	session, err := rt.loadSession()
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}
	if session == "" {
		session, err = rt.promptAndSave()
		if err != nil {
			return nil, err
		}
	}
	body, err := rt.fetch(year, day, session)
	if errors.Is(err, errLoggedOut) {
		if err := rt.clearSession(); err != nil {
			return nil, fmt.Errorf("clear session: %w", err)
		}
		fmt.Fprintln(rt.stderr, "session expired")
		session, err = rt.promptAndSave()
		if err != nil {
			return nil, err
		}
		body, err = rt.fetch(year, day, session)
	}
	return body, err
}

func (rt app) findModuleRoot() (string, error) {
	if rt.moduleRoot != "" {
		return rt.moduleRoot, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, ok := findGoMod(dir)
	if !ok {
		return "", errors.New("go.mod not found")
	}
	return root, nil
}
