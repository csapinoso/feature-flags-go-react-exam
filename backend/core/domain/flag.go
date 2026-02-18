package domain

import "regexp"

var validKeyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type Flag struct {
	key     string
	enabled bool
}

func NewFlag(key string, enabled bool) (Flag, error) {
	if key == "" {
		return Flag{}, ErrEmptyKey
	}
	if !validKeyPattern.MatchString(key) {
		return Flag{}, ErrInvalidKeyFormat
	}
	return Flag{key: key, enabled: enabled}, nil
}

func (f Flag) Key() string  { return f.key }
func (f Flag) IsEnabled() bool { return f.enabled }

func (f *Flag) Enable()  { f.enabled = true }
func (f *Flag) Disable() { f.enabled = false }
func (f *Flag) Toggle()  { f.enabled = !f.enabled }
