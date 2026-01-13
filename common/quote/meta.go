package quote

type Meta struct {
	SchemaVersion string   `json:"schema_version"`
	Status        string   `json:"status"` // ok / stale / partial / invalid
	Producer      string   `json:"producer"`
	Sources       []string `json:"sources"`
	GeneratedTsMs int64    `json:"generated_ts_ms"`
}
