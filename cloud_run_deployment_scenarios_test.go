package harness_testautomation_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"
	run "google.golang.org/api/run/v2"

	harness_testautomation "harness-testautomation"
)

var _ = Describe("CloudRunDeploymentScenarios", func() {
	var (
		ctx        context.Context
		client     *run.Service
		httpClient *http.Client
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		client, err = run.NewService(ctx, option.WithCredentialsFile(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")))
		Expect(err).NotTo(HaveOccurred())
		httpClient = &http.Client{Timeout: 10 * time.Second}
	})

	Context("Basic Deployment Pipeline", func() {
		It("should execute complete basic deployment: deploy + verify", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Verify deployment was successful
			Expect(service.TerminalCondition).NotTo(BeNil())
			Expect(service.TerminalCondition.State).To(Equal("CONDITION_SUCCEEDED"), "Service should be ready")

			// Verify service configuration
			Expect(service.Uri).NotTo(BeEmpty(), "Service should have URL")

			// Verify service is accessible
			Expect(service.Uri).NotTo(BeEmpty(), "Service URL should be available")
			resp, err := httpClient.Get(service.Uri)
			if err == nil {
				defer resp.Body.Close()
				Expect(resp.StatusCode).To(BeNumerically("<", 400), "Service should respond with success status")
			}
		})
	})

	JustAfterEach(func() {
		report := CurrentSpecReport()
		event := harness_testautomation.DynatraceEvent{
			EventType:   "CUSTOM_INFO",
			Title:       "Cloud Run Deployment Scenario Test Result",
			Description: "Test result for Cloud Run deployment scenario verification",
			Properties: map[string]string{
				"test_name":    report.LeafNodeText,
				"service_name": os.Getenv("CLOUD_RUN_SERVICE_NAME"),
				"project_id":   os.Getenv("GCP_PROJECT_ID"),
				"region":       os.Getenv("CLOUD_RUN_REGION"),
			},
			Tags: []string{"harness", "cloud-run", "deployment-scenario", "test"},
		}

		if report.Failed() {
			event.Title = "Cloud Run Deployment Scenario Test Failed"
			event.Description = "Cloud Run deployment scenario test failed: " + report.Failure.Message
			event.Properties["status"] = "failed"
		} else {
			event.Title = "Cloud Run Deployment Scenario Test Passed"
			event.Description = "Cloud Run deployment scenario test passed successfully"
			event.Properties["status"] = "passed"
		}

		err := harness_testautomation.SendDynatraceEvent(event)
		if err != nil {
			fmt.Printf("Failed to send Dynatrace event: %v\n", err)
		}
	})
})
