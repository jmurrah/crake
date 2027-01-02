package initproject

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold"
)

func Paths(root, name string) (destination, receipt string, err error) {
	destination, _, err = scaffold.Destination(root, name)
	if err != nil {
		return "", "", err
	}
	return destination, filepath.Join(filepath.Dir(destination), "."+name+receiptSuffix), nil
}

// Reserve prevents two Crake processes from changing the same guided attempt.
func Reserve(receipt string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(receipt), receiptDirMode); err != nil {
		return nil, err
	}
	path := receipt + lockSuffix
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, receiptFileMode)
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
			return nil, fmt.Errorf("unfinished setup found; run crake init %s", plan.Name)
		}
		return nil, err
	}
	if err := plan.Next.Validate(); err != nil {
		return nil, err
	}
	return &State{Plan: plan, destination: destination, receipt: receipt}, nil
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
	if !info.Mode().IsRegular() || info.Size() > maxReceiptBytes {
		return nil, fmt.Errorf("invalid init receipt at %s", receipt)
	}
	data, err := os.ReadFile(receipt)
	if err != nil {
		return nil, err
	}
	var state State
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&state) != nil || decoder.Decode(new(any)) != io.EOF || state.Name != name || !state.valid() {
		return nil, fmt.Errorf("invalid setup record at %s; check cloud resources before continuing", receipt)
	}
	state.destination, state.receipt = destination, receipt
	return &state, nil
}

func newAttemptID() string {
	var id [integrations.AttemptIDBytes]byte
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
	file, err := os.CreateTemp(filepath.Dir(s.receipt), receiptTempPrefix)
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
	expected := s.ID + "\n"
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

func (s *State) Started() bool { return s.ID != "" }
