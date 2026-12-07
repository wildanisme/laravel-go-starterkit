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

// File is an upload kept by the settings, with the disk it was stored on so
// it stays reachable after uploads move to a bucket or back.
type File struct {
	Disk string `json:"disk"`
	Path string `json:"path"`
}

func (f File) Empty() bool { return f.Path == "" }
