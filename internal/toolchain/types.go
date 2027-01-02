package toolchain

type artifact struct {
	URL      string
	Checksum string
	Member   string
}

type Tool struct {
	Name      string `json:"-"`
	Version   string
	Artifacts map[string]artifact
}
