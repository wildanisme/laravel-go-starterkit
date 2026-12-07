package settings

// Storage points uploads at an S3-compatible bucket: Amazon S3, MinIO,
// Cloudflare R2, DigitalOcean Spaces, Wasabi, and the like. While Enabled
// is false, uploads stay on the server's own disk.
type Storage struct {
	Enabled   bool   `json:"enabled"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	AccessKey string `json:"access_key"`
	// SecretKey is encrypted with the application key, and never sent to
	// the browser.
	SecretKey string `json:"secret_key"`
	PathStyle bool   `json:"path_style"`
	// URL is the base of public links, such as a CDN, when the bucket's own
	// address isn't the one to use.
	URL string `json:"url"`
	// Private buckets are read through links that expire.
	Private bool `json:"private"`
}

func (Storage) Section() string { return "storage" }

func (s Storage) Redacted() any {
	if s.SecretKey != "" {
		s.SecretKey = "[hidden]"
	}

	return s
}
