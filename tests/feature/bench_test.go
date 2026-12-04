package feature_test

import (
	"testing"

	"app/tests"
)

func TestThePlaintextBenchEndpointAnswers(t *testing.T) {
	client := tests.New(t)

	client.Get("/bench/plaintext").AssertOK().AssertSee("Hello, World!")
}

func TestTheJSONBenchEndpointAnswers(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/bench/json").AssertOK().AssertJSON(map[string]string{"message": "Hello, World!"})
}

func TestBenchEndpointsDoNotStartASession(t *testing.T) {
	client := tests.New(t)

	client.Get("/bench/json").AssertOK().AssertCookieMissing("laravel_session")
}
