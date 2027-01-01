package vercel

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// SubmitProduction uploads the app to an exact, previously created project.
func (s *Session) SubmitProduction(ctx context.Context, directory string, target Target, attempt string) error {
	ctx, cancel := context.WithTimeout(ctx, submitTimeout)
	defer cancel()
	if !target.Valid() || !deploymentAttempt.MatchString(attempt) {
		return fmt.Errorf("invalid Vercel production target or deployment attempt")
	}
	args := []string{"deploy", "--yes", "--scope", target.Team, "--project", target.Project, "--prod", "--no-wait", "--no-retry", "--force",
		"--meta", attemptMeta + "=" + attempt}
	cmd := cliCommand(ctx, s.path, args...)
	cmd.Dir = directory
	if s.token != "" {
		cmd.Env = append(cmd.Env, TokenEnv+"="+s.token)
	}
	if err := cmd.Start(); err != nil {
		return errors.Join(ErrSubmissionNotStarted, err)
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("Vercel CLI could not confirm deployment submission")
	}
	return nil
}

// ErrSubmissionNotStarted means the local CLI could not start and no request was sent.
var ErrSubmissionNotStarted = errors.New("Vercel deployment command could not start")

// UnresolvedDeployment means scoped inventory did not confirm the recorded attempt.
type UnresolvedDeployment struct{ Attempt string }

func (e *UnresolvedDeployment) Error() string {
	return fmt.Sprintf("Vercel Production attempt %s is absent from the selected project's inventory; reconcile it before retrying", e.Attempt)
}

type ProductionResult struct {
	URL    string
	Failed bool
}

func (s *Session) WaitProduction(ctx context.Context, target Target, attempt string, submitted bool) (ProductionResult, error) {
	if !target.Valid() || !deploymentAttempt.MatchString(attempt) {
		return ProductionResult{}, fmt.Errorf("invalid Vercel production target or deployment attempt")
	}
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		match, err := s.productionAttempt(ctx, target, attempt)
		if err != nil {
			return ProductionResult{}, err
		}
		if match == nil && !submitted {
			return ProductionResult{}, &UnresolvedDeployment{Attempt: attempt}
		}
		if match != nil {
			switch match.State {
			case readyState:
				alias, err := s.productionAlias(ctx, target, match.ID)
				if err != nil {
					return ProductionResult{}, err
				}
				if alias != "" {
					return ProductionResult{URL: "https://" + alias}, nil
				}
			case "ERROR", "CANCELED":
				return ProductionResult{Failed: true}, fmt.Errorf("Vercel deployment %s ended in state %s", match.ID, match.State)
			case "BUILDING", "INITIALIZING", "QUEUED":
			default:
				return ProductionResult{}, fmt.Errorf("Vercel returned an unrecognized deployment state for %s", match.ID)
			}
		}
		select {
		case <-ctx.Done():
			if match == nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return ProductionResult{}, &UnresolvedDeployment{Attempt: attempt}
			}
			return ProductionResult{}, fmt.Errorf("Vercel Production attempt %s is unverified: %w", attempt, ctx.Err())
		case <-ticker.C:
		}
	}
}

// ConfirmAttemptAbsent checks inventory again after the operator reconciles a submission.
func (s *Session) ConfirmAttemptAbsent(ctx context.Context, target Target, attempt string) error {
	if !target.Valid() || !deploymentAttempt.MatchString(attempt) {
		return fmt.Errorf("invalid Vercel production target or deployment attempt")
	}
	match, err := s.productionAttempt(ctx, target, attempt)
	if err != nil {
		return err
	}
	if match != nil {
		return fmt.Errorf("Vercel now lists the recorded attempt; retry setup to reuse it")
	}
	return nil
}

// productionAttempt searches the selected project's deployments. The v7 list
// endpoint does not document a metadata query parameter, so filter locally.
func (s *Session) productionAttempt(ctx context.Context, target Target, attempt string) (*deployment, error) {
	query := url.Values{"projectId": {target.Project}, "limit": {"100"}}
	var match *deployment
	var previous int64
	for {
		var page deploymentList
		if err := s.api(ctx, deploymentsAPI+"?"+query.Encode(), target.Team, &page); err != nil {
			return nil, err
		}
		if page.Deployments == nil {
			return nil, fmt.Errorf("Vercel did not return the selected project's deployment inventory")
		}
		for _, candidate := range page.Deployments {
			if candidate.Project != target.Project {
				return nil, fmt.Errorf("Vercel returned a deployment outside the selected project")
			}
			if candidate.Meta[attemptMeta] != attempt {
				continue
			}
			if match != nil || candidate.Target != productionTarget ||
				!deploymentID.MatchString(candidate.ID) || candidate.CustomTarget != nil {
				return nil, fmt.Errorf("Vercel deployment did not match the recorded Production attempt")
			}
			copy := candidate
			match = &copy
		}
		if page.Pagination.Next == nil {
			return match, nil
		}
		next := *page.Pagination.Next
		if next <= 0 || (previous != 0 && next >= previous) {
			return nil, fmt.Errorf("Vercel deployment pagination did not advance")
		}
		previous = next
		query.Set("until", strconv.FormatInt(next, 10))
	}
}

// Use a verified alias of this deployment because Standard Protection can gate
// the generated deployment URL while leaving the Production domain accessible.
func (s *Session) productionAlias(ctx context.Context, target Target, deployment string) (string, error) {
	var result struct {
		Aliases []struct{ Alias, Redirect string }
	}
	path := "/v2/deployments/" + deployment + "/aliases?teamId=" + target.Team
	if err := s.api(ctx, path, "", &result); err != nil {
		return "", err
	}
	var name string
	for _, alias := range result.Aliases {
		if alias.Redirect == "" && productionHost.MatchString(alias.Alias) &&
			(name == "" || len(alias.Alias) < len(name) || (len(alias.Alias) == len(name) && alias.Alias < name)) {
			name = alias.Alias
		}
	}
	return name, nil
}
