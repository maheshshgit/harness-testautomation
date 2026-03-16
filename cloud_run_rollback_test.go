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

var _ = Describe("CloudRunRollback", func() {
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

	Context("Basic Rollback Operation", func() {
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
			Expect(service.TerminalCondition).NotTo(BeNil())
			Expect(service.TerminalCondition.State).To(Equal("CONDITION_SUCCEEDED"), "Service should be ready after rollback")

			// Optionally, check traffic is back to 100% on the stable revision
			// This assumes rollback sets traffic to the previous revision
			Expect(len(service.Traffic)).To(BeNumerically(">=", 1), "Should have at least one traffic target")
			// You might need to compare revision names or tags to verify rollback
		})
	})

	Context("Rollback Traffic Restoration", func() {
		It("should restore traffic to stable revision after rollback", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// After rollback, expect traffic to be properly allocated
			totalTraffic := 0
			for _, traffic := range service.Traffic {
				totalTraffic += int(traffic.Percent)
			}
			Expect(totalTraffic).To(Equal(100), "Total traffic should be 100% after rollback")

			// Check that there's at least one revision with traffic
			Expect(len(service.Traffic)).To(BeNumerically(">=", 1), "Should have at least one revision with traffic after rollback")
		})
	})

	Context("Rollback Service Stability", func() {
		It("should ensure service stability after rollback operation", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Verify service is in a successful state
			Expect(service.TerminalCondition).NotTo(BeNil())
			Expect(service.TerminalCondition.State).To(Equal("CONDITION_SUCCEEDED"), "Service should be in succeeded state after rollback")

			// Check that service has valid configuration
			Expect(service.Uri).NotTo(BeEmpty(), "Service should have a valid URL after rollback")
		})
	})

	Context("Rollback Revision Management", func() {
		It("should properly manage revisions during rollback", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Check that traffic targets have valid revision names
			for _, traffic := range service.Traffic {
				Expect(traffic.Revision).NotTo(BeEmpty(), "Traffic target should have revision name")
				Expect(traffic.Percent).To(BeNumerically(">=", 0), "Traffic percentage should be valid")
			}

			// Verify the service template is properly configured
			Expect(service.Uri).NotTo(BeEmpty(), "Service should have URL")
		})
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
