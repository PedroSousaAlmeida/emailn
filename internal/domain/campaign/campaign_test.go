package campaign

import (
	"testing"
	"time"

	"github.com/jaswdr/faker/v2"
	"github.com/stretchr/testify/assert"
)

var (
	name    = "Teste Campaing"
	content = "Teste Content"
	emails  = []string{"email1@email.com", "email2@email.com"}
	fake    = faker.New()
)

func Test_NewCampaign_CreateCampaign(t *testing.T) {

	campaign, _ := NewCampaign(name, content, emails)

	println(campaign.ID.String())

	assert.Equal(t, name, campaign.Name, "Name should be equal to the provided name")
	assert.Equal(t, content, campaign.Content, "Content should be equal to the provided content")
	assert.Equal(t, "pending", campaign.Status, "Status should be equal to 'pending'")
	assert.Equal(t, len(emails), len(campaign.Contacts), "Number of contacts should match the provided emails")

}

func Test_NewCampaign_IDIsNotNil(t *testing.T) {

	name := "Teste Campaing"
	content := "Teste Content"
	emails := []string{"email1@email.com", "email2@email.com"}

	campaign, _ := NewCampaign(name, content, emails)

	assert.NotNil(t, campaign.ID)

}

func Test_NewCampaign_TimestampValidation(t *testing.T) {

	name := "Teste Campaing"
	content := "Teste Content"
	emails := []string{"email1@email.com", "email2@email.com"}
	now := time.Now().Add(-time.Minute)

	campaign, _ := NewCampaign(name, content, emails)

	assert.Greater(t, campaign.CreatedAt, now, "CreatedAt should be greater than now")
	assert.Nil(t, campaign.UpdatedAt, "UpdatedAt should be nil")
	assert.Nil(t, campaign.DeletedAt, "DeletedAt should be nil")

}

func Test_NewCampaign_MustValidateNameMin(t *testing.T) {

	_, err := NewCampaign("", content, emails)

	assert.Equal(t, "Name must be at least 5 characters", err.Error())

}

func Test_NewCampaign_MustValidateNameMax(t *testing.T) {
	_, err := NewCampaign(fake.RandomStringWithLength(31), content, emails)

	assert.Equal(t, "Name must be at most 30 characters", err.Error())

}

func Test_NewCampaign_MustValidateContentMin(t *testing.T) {

	_, err := NewCampaign(name, "", emails)

	assert.NotNil(t, err)
	assert.Equal(t, "Content must be at least 5 characters", err.Error())

}

func Test_NewCampaign_MustValidateContentMax(t *testing.T) {

	_, err := NewCampaign(name, fake.Lorem().Text(1050), emails)

	assert.NotNil(t, err)
	assert.Equal(t, "Content must be at most 1030 characters", err.Error())

}

func Test_NewCampaign_MustValidateContactsMin(t *testing.T) {

	_, err := NewCampaign(name, content, nil)

	assert.NotNil(t, err)
	assert.Equal(t, "Contacts must be at least 1 characters", err.Error())

}

func Test_NewCampaign_MustValidateEmails(t *testing.T) {

	_, err := NewCampaign(name, content, []string{"email1", "email2"})

	assert.Equal(t, "Email must be a valid email", err.Error())

}
