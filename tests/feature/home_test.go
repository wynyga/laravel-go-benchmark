package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageOpensTheBenchmarkForm(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/benchmarks/create")
}
