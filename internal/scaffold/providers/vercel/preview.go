package vercel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold"
	"github.com/jmurrah/crake/internal/scaffold/providers/supabase"
)

type previewAttempt struct {
	Target   vercelapi.Target
	ID       string
	Database string
}

// ReadTarget returns the team and project recorded for a Preview attempt.
func ReadTarget(destination string) (vercelapi.Target, error) {
	attempt, err := readAttempt(destination)
	return attempt.Target, err
}

func readAttempt(destination string) (previewAttempt, error) {
	var attempt previewAttempt
	data, err := os.ReadFile(filepath.Join(destination, previewAttemptFile))
	if err != nil {
		return attempt, fmt.Errorf("read Vercel Preview attempt: %w", err)
	}
	if err := json.Unmarshal(data, &attempt); err != nil || !attempt.Target.Valid() {
		return previewAttempt{}, fmt.Errorf("invalid Vercel Preview attempt")
	}
	id, err := hex.DecodeString(attempt.ID)
	if err != nil || len(id) != previewAttemptBytes || !supabaseapi.ValidRef(attempt.Database) {
		return previewAttempt{}, fmt.Errorf("invalid Vercel Preview attempt ID or database ref")
	}
	return attempt, nil
}

type PreviewTarget struct {
	vercelapi.Target
	AuthEnv        string
	ConnectionName string
}

// Preview deploys a connected app or verifies the previously submitted deployment.
func Preview(ctx context.Context, destination, name string, selected *PreviewTarget, resume bool, getenv func(string) string, progress func(string)) (string, error) {
	ref, err := supabase.ReadProjectRef(destination)
	if err != nil {
		return "", err
	}
	resumeCommand := "crake preview " + name
	if selected != nil {
		resumeCommand += " --connection " + selected.ConnectionName
	}
	resumeCommand += " --resume"
	authEnv := vercelapi.TokenEnv
	var target vercelapi.Target
	if selected == nil {
		target = vercelapi.Target{Team: getenv(vercelapi.TeamEnv), Project: getenv(vercelapi.ProjectEnv)}
	} else {
		target = selected.Target
		if !target.Valid() {
			return "", fmt.Errorf("hosting connection requires valid Vercel team and project IDs")
		}
		if selected.AuthEnv != "" {
			authEnv = selected.AuthEnv
		}
	}
	token := strings.TrimSpace(getenv(authEnv))
	if token == "" {
		return "", fmt.Errorf("set %s before running crake preview", authEnv)
	}
	client := vercelapi.New(token)
	var attempt previewAttempt
	if resume {
		attempt, err = readAttempt(destination)
		if err != nil {
			return "", err
		}
		if attempt.Database != ref {
			return "", fmt.Errorf("Vercel Preview attempt database ref changed")
		}
		if (target.Team != "" && target.Team != attempt.Target.Team) ||
			(target.Project != "" && target.Project != attempt.Target.Project) {
			return "", fmt.Errorf("Vercel team or project differs from the saved Preview attempt")
		}
	} else {
		if !target.Valid() {
			return "", fmt.Errorf("set %s to a team ID and %s to a project ID", vercelapi.TeamEnv, vercelapi.ProjectEnv)
		}
		if _, err := os.Lstat(filepath.Join(destination, previewAttemptFile)); err == nil {
			return "", fmt.Errorf("a Preview attempt already exists; run %s", resumeCommand)
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		path, err := vercelapi.FindCLI(ctx)
		if err != nil {
			return "", err
		}
		if err := scaffold.RequireNodeApp(destination); err != nil {
			return "", err
		}
		databaseURL, key, err := supabase.ReadPublicConfig(destination, ref)
		if err != nil {
			return "", err
		}
		if err := client.CheckBaseline(ctx, target); err != nil {
			return "", err
		}
		var id [previewAttemptBytes]byte
		if _, err := rand.Read(id[:]); err != nil {
			return "", fmt.Errorf("create Vercel Preview attempt ID: %w", err)
		}
		attempt = previewAttempt{Target: target, ID: hex.EncodeToString(id[:]), Database: ref}
		data, err := json.Marshal(attempt)
		if err != nil {
			return "", err
		}
		if err := scaffold.WriteStarterFile(destination, previewAttemptFile, string(data)+"\n"); err != nil {
			return "", err
		}
		if progress != nil {
			progress(fmt.Sprintf("Submitting Vercel Preview for project %s (attempt %s)", target.Project, attempt.ID))
		}
		if err := vercelapi.Deploy(ctx, path, destination, token, target, attempt.ID, ref, databaseURL, key); err != nil {
			return "", fmt.Errorf("%w; run %s", err, resumeCommand)
		}
	}

	saved, err := os.ReadFile(filepath.Join(destination, previewDeploymentFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	id, previewURL, err := client.WaitPreview(ctx, attempt.Target, attempt.ID, ref, strings.TrimSpace(string(saved)))
	if err != nil {
		return "", fmt.Errorf("%w; run %s", err, resumeCommand)
	}
	if err := scaffold.WriteStarterFile(destination, previewDeploymentFile, id+"\n"); err != nil {
		return "", fmt.Errorf("record Vercel deployment %s: %w; run %s", id, err, resumeCommand)
	}
	if err := client.VerifySmoke(ctx, previewURL, getenv(vercelapi.BypassEnv)); err != nil {
		return "", fmt.Errorf("%w at %s; run %s", err, previewURL, resumeCommand)
	}
	return previewURL, nil
}
