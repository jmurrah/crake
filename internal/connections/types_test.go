package connections

import "net/http"

type roundTripFunc func(*http.Request) (*http.Response, error)
