package vercel

import "errors"

// ErrSubmissionNotStarted means the local CLI could not start and no request was sent.
var ErrSubmissionNotStarted = errors.New("Vercel deployment command could not start")

// ErrSignInRequired means the selected Vercel credential cannot authenticate.
var ErrSignInRequired = errors.New("Vercel sign-in required")
