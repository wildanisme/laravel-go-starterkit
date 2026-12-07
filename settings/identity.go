package settings

// Identity is how the site looks wherever it names itself: the panel's
// sidebar and login page, the browser tab, and emails.
type Identity struct {
	Logo     File `json:"logo"`
	LogoDark File `json:"logo_dark"`
	Favicon  File `json:"favicon"`
	// BrandColor is a #rrggbb colour; blank keeps the theme's own accent.
	BrandColor string `json:"brand_color"`
}

func (Identity) Section() string { return "identity" }

// File is a media library file the settings use, with the disk and path
// it had when picked, so pages show it without a query.
type File struct {
	MediaID int64  `json:"media_id"`
	Disk    string `json:"disk"`
	Path    string `json:"path"`
}

func (f File) Empty() bool { return f.Path == "" }
