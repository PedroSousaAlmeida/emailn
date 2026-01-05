package campaign

import (
	"time"

	"github.com/google/uuid"
)

type Contact struct {
	Email string `validate:"email"`
}

type Campaign struct {
	ID        uuid.UUID `validate:"required"`
	Name      string    `validate:"min=5,max=30"`
	CreatedAt time.Time `validate:"required"`
	UpdatedAt *time.Time
	DeletedAt *time.Time
	Content   string    `validate:"min=5,max=1024"`
	Contacts  []Contact `validate:"min=1"`
	Status    string    `validate:"oneof=pending started completed canceled,dive"`
}

func NewCampaign(name string, content string, emails []string) (*Campaign, error) {

	contacts := make([]Contact, len(emails))

	for index, email := range emails {
		contacts[index].Email = email
	}

	return &Campaign{
		ID:        uuid.New(),
		Name:      name,
		Contacts:  contacts,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: nil,
		DeletedAt: nil,
		Status:    "pending",
	}, nil
}
