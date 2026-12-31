//go:build crake_release

package toolchain

import _ "embed"

//go:embed release_assets/supabase.tar.gz
var supabaseArchive string

//go:embed release_assets/vercel.tar.gz
var vercelArchive string

func init() {
	bundledArchives = map[string]string{
		Supabase: supabaseArchive,
		Vercel:   vercelArchive,
	}
}
