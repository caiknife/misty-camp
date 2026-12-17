package types

// UpdateInfo is the frontend-facing description of the update check result.
// It intentionally exposes only the fields the update dialog needs, rather
// than leaking the internal updater provider metadata.
type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	Version        string `json:"version"`
	Notes          string `json:"notes"`
	PublishedAt    string `json:"publishedAt"`
	Size           int64  `json:"size"`
	Artifact       string `json:"artifact"`
}
