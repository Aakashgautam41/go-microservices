package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"os"
	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"
)

type placeOrderFeature struct {
	userID   string
	orderRes *http.Response
}

// Step: Given a user "u1" exists
func (p *placeOrderFeature) aUserExists(userID string) error {
	// Call the User Service
	resp, err := http.Get("http://localhost:8081/users/" + userID)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("expected user %s to exist, got status %d", userID, resp.StatusCode)
	}
	p.userID = userID
	return nil
}

// Step: When I place an order for user "u1"
func (p *placeOrderFeature) iPlaceAnOrderForUser(userID string) error {
	order := map[string]string{"id": "o1", "userId": userID}
	body, _ := json.Marshal(order)

	resp, err := http.Post("http://localhost:8082/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	p.orderRes = resp
	return nil
}

// Step: Then the order should be created successfully
func (p *placeOrderFeature) theOrderShouldBeCreatedSuccessfully() error {
	if p.orderRes == nil {
		return fmt.Errorf("no response from order service")
	}
	defer p.orderRes.Body.Close()
	data, _ := io.ReadAll(p.orderRes.Body)
	if p.orderRes.StatusCode != 201 {
		return fmt.Errorf("expected status 201, got %d: %s", p.orderRes.StatusCode, string(data))
	}
	return nil
}

// Godog test suite wiring
func InitializeScenario(ctx *godog.ScenarioContext) {
	feat := &placeOrderFeature{}

	ctx.Step(`^a user "([^"]*)" exists$`, feat.aUserExists)
	ctx.Step(`^I place an order for user "([^"]*)"$`, feat.iPlaceAnOrderForUser)
	ctx.Step(`^the order should be created successfully$`, feat.theOrderShouldBeCreatedSuccessfully)
}

func TestFeatures(t *testing.T) {
	opts := godog.Options{
		Output: colors.Colored(os.Stdout),
		Format: "pretty",
		Paths:  []string{"features"},
	}
	suite := godog.TestSuite{
    Name:                "place_order",
    ScenarioInitializer: InitializeScenario,
    Options:             &opts,
	}
	if st := suite.Run(); st != 0 {
		t.Fatalf("non-zero status: %d", st)
	}

}
