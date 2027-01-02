package supabase

import "net/http"

type testTransport func(*http.Request) (*http.Response, error)
