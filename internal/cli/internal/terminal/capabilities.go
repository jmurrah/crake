package terminal

import "os"

// IsDumb reports whether the terminal advertises only basic capabilities.
func IsDumb() bool { return os.Getenv(terminalEnv) == dumbTerminal }

// ColorEnabled respects the explicit no-color setting and limited terminals.
func ColorEnabled() bool { return os.Getenv(noColorEnv) == "" && !IsDumb() }
