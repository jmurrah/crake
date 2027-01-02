package toolchain

import "net/http"

type archiveTransport func(*http.Request) (*http.Response, error)
