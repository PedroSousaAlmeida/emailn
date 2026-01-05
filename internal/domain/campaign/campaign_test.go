package campaign

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	name    = "Teste Campaing"
	content = "Teste Content"
	emails  = []string{"email1@email.com", "email2@email.com"}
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

func Test_NewCampaign_MustValidateName(t *testing.T) {

	_, err := NewCampaign("", content, emails)

	assert.Equal(t, "name is required", err.Error())

}

func Test_NewCampaign_MustValidateContent(t *testing.T) {

	_, err := NewCampaign(name, "", emails)

	assert.Equal(t, "content is required", err.Error())

}

func Test_NewCampaign_MustValidateEmails(t *testing.T) {

	_, err := NewCampaign(name, content, []string{})

	assert.Equal(t, "emails is required", err.Error())

}
