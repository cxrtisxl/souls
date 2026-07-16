package entities

import (
	"context"
	"time"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
)

type DefaultEntry struct {
	ID        string     `json:"id"`
	UserId    string     `json:"user_id"`
	Content   string     `json:"content"`
	Embedding []float64  `json:"embedding"`
	Updated   *time.Time `json:"updatedF"`
}

func New(userId string, content string) (*DefaultEntry, error) {
	embedding, err := tools.Embed(content)
	if err != nil {
		return nil, err
	}
	return &DefaultEntry{
		ID:        tools.GenID(),
		UserId:    userId,
		Content:   content,
		Embedding: embedding,
	}, nil
}

func (de *DefaultEntry) UpdateContent(content string) error {
	embedding, err := tools.Embed(content)
	if err != nil {
		return err
	}
	de.Content = content
	de.Embedding = embedding
	return nil
}

func (de *DefaultEntry) Write() {
	row := services.DB.QueryRow(
		context.Background(),
		`insert into entries (id, user_id, content, embedding, updated_at) values ($1, $2, $3, $4, now())
		on conflict (user_id) do
		update set
			content = excluded.content,
			embedding = excluded.embedding,
			updated_at = excluded.updated_at
		returning id, updated_at;`,
	)
	row.Scan(&de.ID, &de.Updated)
}
