package initproject

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold"
)

const (
	receiptSuffix = ".crake-init.json"
	lockSuffix    = ".lock"
	ownerFile     = ".crake-init-owner"
	stateVersion  = 1
)

var attemptID = regexp.MustCompile("^[a-f0-9]{32}$")

type SetupMode string

const (
	ConfigureNow SetupMode = "configure"
	CreateOnly   SetupMode = "create-only"
)

func (m SetupMode) valid() bool {
	return m == "" || m == ConfigureNow || m == CreateOnly
}

type Plan struct {
	Name            string
	DatabaseAccount string
	Organization    string
	Region          string
	HostingAccount  string
	Team            string
	DatabaseSetup   SetupMode
	HostingSetup    SetupMode
	DeployNow       bool
}

func (p Plan) ConfiguresDatabase() bool {
	return p.Organization != "" && p.DatabaseSetup != CreateOnly
}

func (p Plan) ConfiguresHosting() bool {
	return p.Team != "" && p.HostingSetup != CreateOnly
}

func (p Plan) DeploysHosting() bool {
	// Receipts written before setup choices included deployment for selected hosting.
	return p.ConfiguresHosting() && (p.HostingSetup == "" || p.DeployNow)
}

type State struct {
	Version int
	Plan
	ID                string
	AppCreated        bool
	DatabaseRef       string
	DatabasePending   bool
	DatabaseReady     bool
	HostingProject    string
	HostingPending    bool
	DeploymentAttempt string
	DeploymentURL     string
	CleanupStarted    bool

	destination string
	receipt     string
}

func Paths(root, name string) (destination, receipt string, err error) {
	destination, _, err = scaffold.Destination(root, name)
	if err != nil {
		return "", "", err
	}
	return destination, filepath.Join(filepath.Dir(destination), "."+name+receiptSuffix), nil
}

// Reserve prevents two Crake processes from changing the same guided attempt.
func Reserve(receipt string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(receipt), 0755); err != nil {
		return nil, err
	}
	path := receipt + lockSuffix
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("init attempt is locked at %s; check whether another Crake process is running", path)
	}
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return nil, err
	}
	return func() { _ = os.Remove(path) }, nil
}

func New(root string, plan Plan) (*State, error) {
	destination, receipt, err := Paths(root, plan.Name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Lstat(receipt); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return nil, fmt.Errorf("guided init is already recorded; run crake init %s --resume", plan.Name)
		}
		return nil, err
	}
	state := &State{Version: stateVersion, Plan: plan, ID: newAttemptID(), destination: destination, receipt: receipt}
	return state, state.save()
}

func Load(root, name string) (*State, error) {
	destination, receipt, err := Paths(root, name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(receipt)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 64*1024 {
		return nil, fmt.Errorf("invalid init receipt at %s", receipt)
	}
	data, err := os.ReadFile(receipt)
	if err != nil {
		return nil, err
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil || state.Version != stateVersion || state.Name != name ||
		!state.DatabaseSetup.valid() || !state.HostingSetup.valid() || !attemptID.MatchString(state.ID) || (state.DeploymentAttempt != "" && !attemptID.MatchString(state.DeploymentAttempt)) {
		return nil, fmt.Errorf("invalid init receipt at %s", receipt)
	}
	state.destination, state.receipt = destination, receipt
	return &state, nil
}

func newAttemptID() string {
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func (s *State) Destination() string { return s.destination }

func (s *State) target() vercel.Target {
	return vercel.Target{Team: s.Team, Project: s.HostingProject}
}

func (s *State) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(s.receipt), ".crake-init-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.receipt)
}

func (s *State) ownsApp() bool {
	return s.hasMarker(s.ID+"\n") || s.HasPartialApp()
}

func (s *State) HasPartialApp() bool {
	return s.hasMarker(s.partialMarker())
}

func (s *State) partialMarker() string {
	return s.ID + "\npartial\n"
}

func (s *State) hasMarker(expected string) bool {
	info, err := os.Lstat(s.destination)
	if err != nil || !info.IsDir() {
		return false
	}
	marker := filepath.Join(s.destination, ownerFile)
	info, err = os.Lstat(marker)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(expected)) {
		return false
	}
	data, err := os.ReadFile(marker)
	return err == nil && string(data) == expected
}

func (s *State) ResetPartialApp() error {
	if s.AppCreated || !s.HasPartialApp() {
		return fmt.Errorf("partial app ownership could not be verified at %s", s.destination)
	}
	return os.RemoveAll(s.destination)
}
