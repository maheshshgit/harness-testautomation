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
	run "google.golang.org/api/run/v1"

	harness_testautomation "harness-testautomation"
)

var _ = Describe("CloudRunVerify", func() {
	var (
		ctx        context.Context
		client     *run.APIService
		httpClient *http.Client
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		client, err = run.NewService(ctx, option.WithCredentialsFile(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")))
		Expect(err).NotTo(HaveOccurred())
		httpClient = &http.Client{Timeout: 10 * time.Second}
	})

	It("should verify the Cloud Run service is healthy and accessible", func() {
		serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
		projectID := os.Getenv("GCP_PROJECT_ID")
		region := os.Getenv("CLOUD_RUN_REGION")

		Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
		Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
		Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

		service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
		Expect(err).NotTo(HaveOccurred())
		Expect(service).NotTo(BeNil())

		// Check service URL
		Expect(service.Status.Url).NotTo(BeEmpty(), "Service URL should be available")

		// Optional: Make an HTTP request to verify accessibility
		resp, err := httpClient.Get(service.Status.Url)
		if err == nil {
			defer resp.Body.Close()
			Expect(resp.StatusCode).To(BeNumerically("<", 400), "Service should respond with success status")
		} else {
			// If request fails, at least check that the service is ready
			for _, condition := range service.Status.Conditions {
				if condition.Type == "Ready" {
					Expect(condition.Status).To(Equal("True"), "Service should be ready")
				}
			}
		}
	})

	JustAfterEach(func() {
		report := CurrentSpecReport()
		event := harness_testautomation.DynatraceEvent{
			EventType:   "CUSTOM_INFO",
			Title:       "Cloud Run Verify Test Result",
			Description: "Test result for Cloud Run service verification",
			Properties: map[string]string{
				"test_name":    report.LeafNodeText,
				"service_name": os.Getenv("CLOUD_RUN_SERVICE_NAME"),
				"project_id":   os.Getenv("GCP_PROJECT_ID"),
				"region":       os.Getenv("CLOUD_RUN_REGION"),
			},
			Tags: []string{"harness", "cloud-run", "verify", "test"},
		}

		if report.Failed() {
			event.Title = "Cloud Run Verify Test Failed"
			event.Description = "Cloud Run verify test failed: " + report.Failure.Message
			event.Properties["status"] = "failed"
		} else {
			event.Title = "Cloud Run Verify Test Passed"
			event.Description = "Cloud Run verify test passed successfully"
			event.Properties["status"] = "passed"
		}

		err := harness_testautomation.SendDynatraceEvent(event)
		if err != nil {
			fmt.Printf("Failed to send Dynatrace event: %v\n", err)
		}
	})
})
