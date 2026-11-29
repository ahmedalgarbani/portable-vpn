//go:build !windows

package sysproxy

const supported = false

func query() (Settings, error) { return Settings{}, ErrUnsupported }

func apply(Settings) error { return ErrUnsupported }
