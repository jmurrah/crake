package initproject

import "net/http"

type providerTransport func(*http.Request) (*http.Response, error)
