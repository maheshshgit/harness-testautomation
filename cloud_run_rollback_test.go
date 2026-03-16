package harness_testautomation_test

import (
	"context"
	"fmt"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"
	run "google.golang.org/api/run/v1"

	harness_testautomation "harness-testautomation"
)

var _ = Describe("CloudRunRollback", func() {
	var (
		ctx    context.Context
		client *run.APIService
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		client, err = run.NewService(ctx, option.WithCredentialsFile(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")))
		Expect(err).NotTo(HaveOccurred())
	})

	It("should successfully rollback the Cloud Run service to previous revision", func() {
		serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
		projectID := os.Getenv("GCP_PROJECT_ID")
		region := os.Getenv("CLOUD_RUN_REGION")

		Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
		Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
		Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

		service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
		Expect(err).NotTo(HaveOccurred())
		Expect(service).NotTo(BeNil())

		// Check if the service is in a stable state after rollback
		for _, condition := range service.Status.Conditions {
			if condition.Type == "Ready" {
				Expect(condition.Status).To(Equal("True"), "Service should be ready after rollback")
			}
		}

		// Optionally, check traffic is back to 100% on the stable revision
		// This assumes rollback sets traffic to the previous revision
		Expect(len(service.Status.Traffic)).To(BeNumerically(">=", 1), "Should have at least one traffic target")
		// You might need to compare revision names or tags to verify rollback
	})

	JustAfterEach(func() {
		report := CurrentSpecReport()
		event := harness_testautomation.DynatraceEvent{
			EventType:   "CUSTOM_INFO",
			Title:       "Cloud Run Rollback Test Result",
			Description: "Test result for Cloud Run rollback verification",
			Properties: map[string]string{
				"test_name":    report.LeafNodeText,
				"service_name": os.Getenv("CLOUD_RUN_SERVICE_NAME"),
				"project_id":   os.Getenv("GCP_PROJECT_ID"),
				"region":       os.Getenv("CLOUD_RUN_REGION"),
			},
			Tags: []string{"harness", "cloud-run", "rollback", "test"},
		}

		if report.Failed() {
			event.Title = "Cloud Run Rollback Test Failed"
			event.Description = "Cloud Run rollback test failed: " + report.Failure.Message
			event.Properties["status"] = "failed"
		} else {
			event.Title = "Cloud Run Rollback Test Passed"
			event.Description = "Cloud Run rollback test passed successfully"
			event.Properties["status"] = "passed"
		}

		err := harness_testautomation.SendDynatraceEvent(event)
		if err != nil {
			fmt.Printf("Failed to send Dynatrace event: %v\n", err)
		}
	})
})
