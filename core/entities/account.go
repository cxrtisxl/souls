package entities

// Embedding is ommited
type Account struct {
	ID          string `json:"id"`
	UserId      string `json:"-"` // Should be ommited
	Content     string `json:"content"`
	ContactData Links  `json:"links"`
}
