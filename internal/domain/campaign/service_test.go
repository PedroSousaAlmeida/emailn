package campaign

import (
	"emailn/internal/contract"
	internalerrors "emailn/internal/internalErrors"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type repositoryMock struct {
	mock.Mock
}

func (r *repositoryMock) Save(campaign *Campaign) error {
	args := r.Called(campaign)
	return args.Error(0)
}

var (
	newCampaign = contract.NewCampaign{
		Name:    "Teste Y dahwldwahl",
		Content: "Body teste dawldawolh",
		Emails:  []string{"email1@email.com", "email2@email.com"},
	}
	service = Service{}
)

func Test_Create_Campaign(t *testing.T) {

	repoMock := new(repositoryMock)
	repoMock.On("Save", mock.Anything).Return(nil)

	service := Service{Repository: repoMock}

	id, err := service.Create(newCampaign)

	assert.NotNil(t, id)
	assert.Nil(t, err)

}

func Test_Create_ValidateDomainError(t *testing.T) {

	newCampaignInvalid := contract.NewCampaign{
		Name:    "",
		Content: "Body teste dawldawolh",
		Emails:  []string{"email1@email.com", "email2@email.com"},
	}

	service := Service{}

	_, err := service.Create(newCampaignInvalid)

	assert.False(t, errors.Is(internalerrors.ErrInternal, err))

}

func Test_Create_SaveCampaign(t *testing.T) {

	repoMock := new(repositoryMock)

	newCampaign := contract.NewCampaign{
		Name:    "Teste Y",
		Content: "Body teste",
		Emails:  []string{"email1@email.com", "email2@email.com"},
	}

	repoMock.On("Save", mock.MatchedBy(func(campaign *Campaign) bool {
		if campaign.Name != newCampaign.Name {
			return false
		}
		if campaign.Content != newCampaign.Content {
			return false
		}
		if len(campaign.Contacts) != len(newCampaign.Emails) {
			return false
		}
		return true
	})).Return(nil)

	service.Repository = repoMock

	service.Create(newCampaign)

	repoMock.AssertExpectations(t)

}

func Test_Create_ValidateRepositorySave(t *testing.T) {

	repoMock := new(repositoryMock)

	newCampaign := contract.NewCampaign{
		Name:    "Teste Y",
		Content: "Body teste",
		Emails:  []string{"email1@email.com", "email2@email.com"},
	}

	repoMock.On("Save", mock.Anything).Return(errors.New("error to save on database"))
	service.Repository = repoMock

	_, err := service.Create(newCampaign)

	assert.True(t, errors.Is(internalerrors.ErrInternal, err))

}
