package entities

type Links struct {
	Email    string   `json:"email,omitempty"`
	X        string   `json:"x,omitempty"`
	Bluesky  string   `json:"bluesky,omitempty"`
	LinkedIn string   `json:"linkedin,omitempty"`
	SubStack string   `json:"substack,omitempty"`
	Telegram string   `json:"telegram,omitempty"`
	Discord  string   `json:"discord,omitempty"`
	YouTube  string   `json:"youtube,omitempty"`
	Github   string   `json:"github,omitempty"`
	Other    []string `json:"other,omitempty"`
}
