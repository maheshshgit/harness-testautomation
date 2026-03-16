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

var _ = Describe("CloudRunDeploy", func() {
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

	It("should successfully deploy the Cloud Run service", func() {
		serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
		projectID := os.Getenv("GCP_PROJECT_ID")
		region := os.Getenv("CLOUD_RUN_REGION")

		Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
		Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
		Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

		service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
		Expect(err).NotTo(HaveOccurred())
		Expect(service).NotTo(BeNil())
		Expect(service.Status.Conditions).NotTo(BeEmpty())

		// Check if the service is ready
		for _, condition := range service.Status.Conditions {
			if condition.Type == "Ready" {
				Expect(condition.Status).To(Equal("True"), "Service should be ready")
			}
		}
	})

	JustAfterEach(func() {
		report := CurrentSpecReport()
		event := harness_testautomation.DynatraceEvent{
			EventType:   "CUSTOM_INFO",
			Title:       "Cloud Run Deploy Test Result",
			Description: "Test result for Cloud Run deployment verification",
			Properties: map[string]string{
				"test_name":    report.LeafNodeText,
				"service_name": os.Getenv("CLOUD_RUN_SERVICE_NAME"),
				"project_id":   os.Getenv("GCP_PROJECT_ID"),
				"region":       os.Getenv("CLOUD_RUN_REGION"),
			},
			Tags: []string{"harness", "cloud-run", "deploy", "test"},
		}

		if report.Failed() {
			event.Title = "Cloud Run Deploy Test Failed"
			event.Description = "Cloud Run deployment test failed: " + report.Failure.Message
			event.Properties["status"] = "failed"
		} else {
			event.Title = "Cloud Run Deploy Test Passed"
			event.Description = "Cloud Run deployment test passed successfully"
			event.Properties["status"] = "passed"
		}

		err := harness_testautomation.SendDynatraceEvent(event)
		if err != nil {
			// Log error but don't fail the test
			fmt.Printf("Failed to send Dynatrace event: %v\n", err)
		}
	})
})
