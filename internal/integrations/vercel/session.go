package vercel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/jmurrah/crake/internal/toolchain"
)

// Session uses supported Vercel CLI authentication without reading its credential store.
type Session struct {
	path  string
	token string
}

func OpenSession(ctx context.Context, token string) (*Session, error) {
	path, err := toolchain.Lookup(ctx, toolchain.Vercel)
	if err != nil {
		return nil, err
	}
	return &Session{path: path, token: token}, nil
}

func (s *Session) Login(ctx context.Context, input *os.File, output io.Writer) error {
	command := cliCommand(ctx, s.path, "login")
	command.Env = slices.DeleteFunc(command.Env, func(entry string) bool {
		return strings.HasPrefix(strings.ToUpper(entry), "CI=")
	})
	command.Stdin, command.Stdout, command.Stderr = input, output, output
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("Vercel sign-in did not complete")
	}
	s.token = ""
	return nil
}

// ErrSignInRequired means the selected Vercel credential cannot authenticate.
var ErrSignInRequired = errors.New("Vercel sign-in required")

func (s *Session) Account(ctx context.Context) (string, error) {
	var result struct {
		User struct{ Username string }
	}
	if err := s.api(ctx, "/v2/user", "", &result); err != nil {
		if failure, ok := err.(*apiFailure); ok {
			switch failure.code {
			case "login_required", "not_authorized", "unauthorized":
				return "", ErrSignInRequired
			}
		}
		return "", err
	}
	if result.User.Username == "" {
		return "", fmt.Errorf("Vercel response is missing the signed-in username")
	}
	return result.User.Username, nil
}

type Team struct {
	ID, Slug, Name string
}

func (s *Session) Teams(ctx context.Context) ([]Team, error) {
	var teams []Team
	var cursor int64
	for {
		var page struct {
			Teams      []Team
			Pagination struct{ Next int64 }
		}
		path := teamsAPI
		if cursor != 0 {
			path += "?until=" + strconv.FormatInt(cursor, 10)
		}
		if err := s.api(ctx, path, "", &page); err != nil {
			return nil, err
		}
		for _, team := range page.Teams {
			if teamID.MatchString(team.ID) {
				teams = append(teams, team)
			}
		}
		if page.Pagination.Next == 0 {
			return teams, nil
		}
		if cursor != 0 && page.Pagination.Next >= cursor {
			return nil, fmt.Errorf("Vercel team pagination did not advance")
		}
		cursor = page.Pagination.Next
	}
}
