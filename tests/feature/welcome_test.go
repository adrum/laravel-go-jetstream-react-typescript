package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestUnknownPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertInertia("Error").AssertProp("error.status", 404)
}
