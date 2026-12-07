package settings

// Networks are the social networks the site may link to, in the order
// they are shown.
var Networks = []string{"facebook", "instagram", "x", "youtube", "tiktok", "linkedin", "whatsapp"}

// Social links the site's accounts, by network; a network left out has no
// account.
type Social struct {
	Links map[string]string `json:"links"`
}

func (Social) Section() string { return "social" }
