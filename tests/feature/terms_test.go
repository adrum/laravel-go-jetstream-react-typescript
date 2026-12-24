package feature_test

import (
	"strings"
	"testing"

	"app/support/features"
	"app/tests"
)

func TestTheTermsAndPrivacyPolicyRender(t *testing.T) {
	if !features.TermsAndPrivacyPolicy {
		t.Skip("The terms of service and privacy policy are not enabled.")
	}

	client := tests.New(t)

	terms := client.Get("/terms-of-service").AssertOK().AssertInertia("TermsOfService").Prop[string]("terms")
	if !strings.Contains(terms, "<h1>Terms of Service</h1>") {
		t.Errorf("terms = %q", terms)
	}

	policy := client.Get("/privacy-policy").AssertOK().AssertInertia("PrivacyPolicy").Prop[string]("policy")
	if !strings.Contains(policy, "<h1>Privacy Policy</h1>") {
		t.Errorf("policy = %q", policy)
	}
}

func TestTheTermsAndPrivacyPolicyAreMissingWhenDisabled(t *testing.T) {
	if features.TermsAndPrivacyPolicy {
		t.Skip("The terms of service and privacy policy are enabled.")
	}

	client := tests.New(t)

	client.Get("/terms-of-service").AssertNotFound()
}
