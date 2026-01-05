package campaign

import (
	internalerrors "emailn/internal/internalErrors"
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
	Content   string    `validate:"min=5,max=1030"`
	Contacts  []Contact `validate:"min=1,dive"`
	Status    string    `validate:"oneof=pending started completed canceled"`
}

func NewCampaign(name string, content string, emails []string) (*Campaign, error) {

	contacts := make([]Contact, len(emails))

	for index, email := range emails {
		contacts[index].Email = email
	}

	campaign := &Campaign{
		ID:        uuid.New(),
		Name:      name,
		Contacts:  contacts,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: nil,
		DeletedAt: nil,
		Status:    "pending",
	}

	err := internalerrors.ValidateStruct(campaign)

	if err == nil {
		return campaign, nil
	}

	return nil, err

}
