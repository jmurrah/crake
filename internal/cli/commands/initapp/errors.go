package initapp

import "errors"

var errResume = errors.New("unfinished setup")

var errBack = errors.New("previous setting")

var errCancelled = errors.New("project setup cancelled")
