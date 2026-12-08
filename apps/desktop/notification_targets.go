package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	localruntime "github.com/Tangerg/flame/packages/local-runtime"
)

const notificationTargetsFile = "desktop-notification-targets.json"

// notificationTargets remembers which installed view a notification opens.
// MyGo reports a click by notification ID, also after a relaunch, so the
// mapping must outlive the process that showed the notification.
type notificationTargets struct {
	mu   sync.Mutex
	path string
}

func newNotificationTargets(directory localruntime.DataDirectory) *notificationTargets {
	return &notificationTargets{path: filepath.Join(directory.Path(), notificationTargetsFile)}
}

func (s *notificationTargets) put(id, target string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	targets, err := s.load()
	if err != nil {
		return err
	}
	targets[id] = target
	return s.store(targets)
}

func (s *notificationTargets) take(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	targets, err := s.load()
	if err != nil {
		return "", err
	}
	target, found := targets[id]
	if !found {
		return "", nil
	}
	delete(targets, id)
	if err := s.store(targets); err != nil {
		return "", err
	}
	return target, nil
}

func (s *notificationTargets) remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	targets, err := s.load()
	if err != nil {
		return err
	}
	if _, found := targets[id]; !found {
		return nil
	}
	delete(targets, id)
	return s.store(targets)
}

func (s *notificationTargets) load() (map[string]string, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var targets map[string]string
	if err := json.Unmarshal(data, &targets); err != nil {
		return nil, fmt.Errorf("decode %s: %w", notificationTargetsFile, err)
	}
	if targets == nil {
		targets = map[string]string{}
	}
	return targets, nil
}

func (s *notificationTargets) store(targets map[string]string) error {
	if len(targets) == 0 {
		if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := json.Marshal(targets)
	if err != nil {
		return err
	}
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, ".desktop-notification-targets-*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	cleanup := func() error {
		return errors.Join(temporary.Close(), os.Remove(name))
	}
	if err := temporary.Chmod(0o600); err != nil {
		return errors.Join(err, cleanup())
	}
	if _, err := temporary.Write(data); err != nil {
		return errors.Join(err, cleanup())
	}
	if err := temporary.Close(); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	if err := os.Rename(name, s.path); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	return nil
}
