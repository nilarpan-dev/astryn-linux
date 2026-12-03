package apm

const SchemaVersion = 1

// Spec is the human-maintained input to the package builder. Files are derived
// from the staging tree and cannot be supplied by the caller.
type Spec struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Release      string   `json:"release"`
	Architecture string   `json:"architecture"`
	Description  string   `json:"description"`
	License      string   `json:"license"`
	Dependencies []string `json:"dependencies,omitempty"`
}

type FileRecord struct {
	Path       string `json:"path"`
	Type       string `json:"type"` // file, directory, symlink
	Mode       uint32 `json:"mode"`
	Size       int64  `json:"size,omitempty"`
	SHA256     string `json:"sha256,omitempty"`
	LinkTarget string `json:"link_target,omitempty"`
}

type Metadata struct {
	SchemaVersion int          `json:"schema_version"`
	Name          string       `json:"name"`
	Version       string       `json:"version"`
	Release       string       `json:"release"`
	Architecture  string       `json:"architecture"`
	Description   string       `json:"description"`
	License       string       `json:"license"`
	Dependencies  []string     `json:"dependencies,omitempty"`
	Files         []FileRecord `json:"files"`
}
