package application_test

import (
	"errors"
	"feature-flags-backend/core/application"
	"feature-flags-backend/core/domain"
	"testing"
)

type mockRepo struct {
	flags   map[string]domain.Flag
	findErr error
	saveErr error
	updErr  error
}

func newMockRepo(flags ...domain.Flag) *mockRepo {
	m := &mockRepo{flags: make(map[string]domain.Flag)}
	for _, f := range flags {
		m.flags[f.Key()] = f
	}
	return m
}

func (m *mockRepo) FindAll() ([]domain.Flag, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	out := make([]domain.Flag, 0, len(m.flags))
	for _, f := range m.flags {
		out = append(out, f)
	}
	return out, nil
}

func (m *mockRepo) FindByKey(key string) (domain.Flag, error) {
	if m.findErr != nil {
		return domain.Flag{}, m.findErr
	}
	f, ok := m.flags[key]
	if !ok {
		return domain.Flag{}, domain.ErrFlagNotFound
	}
	return f, nil
}

func (m *mockRepo) Save(flag domain.Flag) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	if _, exists := m.flags[flag.Key()]; exists {
		return domain.ErrFlagAlreadyExists
	}
	m.flags[flag.Key()] = flag
	return nil
}

func (m *mockRepo) Update(flag domain.Flag) error {
	if m.updErr != nil {
		return m.updErr
	}
	if _, exists := m.flags[flag.Key()]; !exists {
		return domain.ErrFlagNotFound
	}
	m.flags[flag.Key()] = flag
	return nil
}

// --- tests ---

func mustFlag(t *testing.T, key string, enabled bool) domain.Flag {
	t.Helper()
	f, err := domain.NewFlag(key, enabled)
	if err != nil {
		t.Fatalf("failed to create flag %q: %v", key, err)
	}
	return f
}

func TestListFlags(t *testing.T) {
	t.Run("returns all flags", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "a", true), mustFlag(t, "b", false))
		svc := application.NewFlagService(repo)

		flags, err := svc.ListFlags()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(flags) != 2 {
			t.Fatalf("expected 2 flags, got %d", len(flags))
		}
	})

	t.Run("returns empty slice when no flags", func(t *testing.T) {
		svc := application.NewFlagService(newMockRepo())

		flags, err := svc.ListFlags()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(flags) != 0 {
			t.Fatalf("expected 0 flags, got %d", len(flags))
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		repo := newMockRepo()
		repo.findErr = errors.New("db down")
		svc := application.NewFlagService(repo)

		_, err := svc.ListFlags()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestGetFlag(t *testing.T) {
	t.Run("returns existing flag", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "my-flag", true))
		svc := application.NewFlagService(repo)

		flag, err := svc.GetFlag("my-flag")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if flag.Key() != "my-flag" {
			t.Fatalf("expected key %q, got %q", "my-flag", flag.Key())
		}
		if !flag.IsEnabled() {
			t.Fatal("expected flag to be enabled")
		}
	})

	t.Run("returns ErrFlagNotFound for missing flag", func(t *testing.T) {
		svc := application.NewFlagService(newMockRepo())

		_, err := svc.GetFlag("nope")
		if !errors.Is(err, domain.ErrFlagNotFound) {
			t.Fatalf("expected ErrFlagNotFound, got %v", err)
		}
	})
}

func TestCreateFlag(t *testing.T) {
	t.Run("creates a new flag", func(t *testing.T) {
		repo := newMockRepo()
		svc := application.NewFlagService(repo)

		flag, err := svc.CreateFlag("new-flag", true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if flag.Key() != "new-flag" || !flag.IsEnabled() {
			t.Fatalf("unexpected flag state: %+v", flag)
		}
		if _, ok := repo.flags["new-flag"]; !ok {
			t.Fatal("flag not persisted in repository")
		}
	})

	t.Run("rejects empty key", func(t *testing.T) {
		svc := application.NewFlagService(newMockRepo())

		_, err := svc.CreateFlag("", false)
		if !errors.Is(err, domain.ErrEmptyKey) {
			t.Fatalf("expected ErrEmptyKey, got %v", err)
		}
	})

	t.Run("rejects invalid key format", func(t *testing.T) {
		svc := application.NewFlagService(newMockRepo())

		_, err := svc.CreateFlag("bad key!", false)
		if !errors.Is(err, domain.ErrInvalidKeyFormat) {
			t.Fatalf("expected ErrInvalidKeyFormat, got %v", err)
		}
	})

	t.Run("rejects duplicate key", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "dup", false))
		svc := application.NewFlagService(repo)

		_, err := svc.CreateFlag("dup", true)
		if !errors.Is(err, domain.ErrFlagAlreadyExists) {
			t.Fatalf("expected ErrFlagAlreadyExists, got %v", err)
		}
	})

	t.Run("propagates repository save error", func(t *testing.T) {
		repo := newMockRepo()
		repo.saveErr = errors.New("disk full")
		svc := application.NewFlagService(repo)

		_, err := svc.CreateFlag("x", true)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestToggleFlag(t *testing.T) {
	t.Run("enables a disabled flag", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "feat", false))
		svc := application.NewFlagService(repo)

		flag, err := svc.ToggleFlag("feat", true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !flag.IsEnabled() {
			t.Fatal("expected flag to be enabled")
		}
		if !repo.flags["feat"].IsEnabled() {
			t.Fatal("repository not updated")
		}
	})

	t.Run("disables an enabled flag", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "feat", true))
		svc := application.NewFlagService(repo)

		flag, err := svc.ToggleFlag("feat", false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if flag.IsEnabled() {
			t.Fatal("expected flag to be disabled")
		}
	})

	t.Run("returns ErrFlagNotFound for missing flag", func(t *testing.T) {
		svc := application.NewFlagService(newMockRepo())

		_, err := svc.ToggleFlag("missing", true)
		if !errors.Is(err, domain.ErrFlagNotFound) {
			t.Fatalf("expected ErrFlagNotFound, got %v", err)
		}
	})

	t.Run("propagates repository update error", func(t *testing.T) {
		repo := newMockRepo(mustFlag(t, "feat", false))
		repo.updErr = errors.New("write failed")
		svc := application.NewFlagService(repo)

		_, err := svc.ToggleFlag("feat", true)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}
