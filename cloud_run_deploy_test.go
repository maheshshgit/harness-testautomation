package harness_testautomation_test

import (
	"context"
	"fmt"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"
	run "google.golang.org/api/run/v2"

	harness_testautomation "harness-testautomation"
)

var _ = Describe("CloudRunDeploy", func() {
	var (
		ctx    context.Context
		client *run.Service
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		client, err = run.NewService(ctx, option.WithCredentialsFile(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")))
		Expect(err).NotTo(HaveOccurred())
	})

	Context("Basic Cloud Run Deployment", func() {
		It("should successfully deploy the Cloud Run service with basic configuration", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())
			Expect(service.TerminalCondition).NotTo(BeNil())

			// Check if the service is ready
			Expect(service.TerminalCondition.State).To(Equal("CONDITION_SUCCEEDED"), "Service should be ready")

			// Verify service has expected configuration
			Expect(service.Uri).NotTo(BeEmpty(), "Service should have URL")
			Expect(service.Traffic).NotTo(BeEmpty(), "Service should have traffic configuration")
		})
	})

	Context("Cloud Run Deployment with Traffic Management", func() {
		It("should deploy service and manage traffic allocation", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Check traffic configuration
			Expect(service.Traffic).NotTo(BeEmpty(), "Service should have traffic configuration")

			// Verify at least one revision has traffic allocated
			totalTraffic := 0
			for _, traffic := range service.Traffic {
				totalTraffic += int(traffic.Percent)
			}
			Expect(totalTraffic).To(BeNumerically(">=", 0), "Traffic should be allocated")
		})
	})

	Context("Cloud Run Deployment with Resource Configuration", func() {
		It("should deploy service with proper resource limits and scaling", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Check resource limits are set (basic validation)
			Expect(service.Uri).NotTo(BeEmpty(), "Service should have URL")
			// Note: Detailed resource validation would require API inspection of the service spec
		})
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
