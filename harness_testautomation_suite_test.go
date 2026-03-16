package harness_testautomation_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHarnessTestautomation(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "HarnessTestautomation Suite")
}
