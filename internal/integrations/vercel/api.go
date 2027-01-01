package vercel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type apiFailure struct{ code string }

func (e *apiFailure) Error() string {
	if e.code == "" {
		return "Vercel CLI could not confirm the API request"
	}
	return "Vercel API error: " + e.code
}

func (s *Session) api(ctx context.Context, endpoint, scope string, result any, options ...string) error {
	return s.apiInput(ctx, endpoint, scope, result, "", options...)
}

func (s *Session) apiInput(ctx context.Context, endpoint, scope string, result any, input string, options ...string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	args := append([]string{"api", endpoint, "--raw", "--no-retry"}, options...)
	if scope != "" {
		args = append(args, "--scope", scope)
	}
	cmd := cliCommand(ctx, s.path, args...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	if s.token != "" {
		cmd.Env = append(cmd.Env, TokenEnv+"="+s.token)
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var envelope struct {
		Status, Reason string
		Error          struct{ Code string }
	}
	if json.Unmarshal(out, &envelope) == nil {
		code := envelope.Error.Code
		if envelope.Status == "error" {
			code = envelope.Reason
		}
		if apiErrorCode.MatchString(code) {
			return &apiFailure{code: code}
		}
	}
	if err != nil {
		return &apiFailure{}
	}
	if result != nil && json.Unmarshal(out, result) != nil {
		return fmt.Errorf("Vercel CLI returned an invalid API response")
	}
	return nil
}
