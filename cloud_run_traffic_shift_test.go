package harness_testautomation_test

import (
	"context"
	"fmt"
	"os"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"
	run "google.golang.org/api/run/v2"

	harness_testautomation "harness-testautomation"
)

var _ = Describe("CloudRunTrafficShift", func() {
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

	Context("Traffic Shift to New Revision", func() {
		It("should successfully shift traffic to the new service revision", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")
			expectedTrafficPercent := os.Getenv("EXPECTED_TRAFFIC_PERCENT")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")
			Expect(expectedTrafficPercent).NotTo(BeEmpty(), "EXPECTED_TRAFFIC_PERCENT must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Check traffic allocation
			totalTraffic := 0
			for _, traffic := range service.Traffic {
				totalTraffic += int(traffic.Percent)
			}
			Expect(totalTraffic).To(Equal(100), "Total traffic should be 100%")

			// Check if expected traffic is allocated (this is a simple check; adjust based on your logic)
			expectedPercent, err := strconv.Atoi(expectedTrafficPercent)
			Expect(err).NotTo(HaveOccurred())
			found := false
			for _, traffic := range service.Traffic {
				if int(traffic.Percent) == expectedPercent {
					found = true
					break
				}
			}
			Expect(found).To(BeTrue(), "Expected traffic percentage should be allocated")
		})
	})

	Context("Blue-Green Deployment Traffic Shift", func() {
		It("should shift 100% traffic to new revision (blue-green)", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// In blue-green deployment, expect 100% traffic to one revision
			Expect(len(service.Traffic)).To(BeNumerically(">=", 1), "Should have at least one traffic target")

			// Check that there's a revision with 100% traffic
			hasFullTraffic := false
			for _, traffic := range service.Traffic {
				if traffic.Percent == 100 {
					hasFullTraffic = true
					break
				}
			}
			Expect(hasFullTraffic).To(BeTrue(), "Blue-green deployment should have 100% traffic on one revision")
		})
	})

	Context("Canary Deployment Traffic Shift", func() {
		It("should gradually shift traffic for canary deployment", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// In canary deployment, expect multiple revisions with traffic
			Expect(len(service.Traffic)).To(BeNumerically(">=", 1), "Should have traffic targets")

			// Check that traffic percentages are reasonable
			totalTraffic := 0
			for _, traffic := range service.Traffic {
				totalTraffic += int(traffic.Percent)
			}
			Expect(totalTraffic).To(Equal(100), "Total traffic should be 100%")

			// Note: This test may need adjustment based on your canary strategy
			// For now, we just verify traffic is properly allocated
		})
	})

	Context("Traffic Shift Validation", func() {
		It("should validate traffic distribution across revisions", func() {
			serviceName := os.Getenv("CLOUD_RUN_SERVICE_NAME")
			projectID := os.Getenv("GCP_PROJECT_ID")
			region := os.Getenv("CLOUD_RUN_REGION")

			Expect(serviceName).NotTo(BeEmpty(), "CLOUD_RUN_SERVICE_NAME must be set")
			Expect(projectID).NotTo(BeEmpty(), "GCP_PROJECT_ID must be set")
			Expect(region).NotTo(BeEmpty(), "CLOUD_RUN_REGION must be set")

			service, err := client.Projects.Locations.Services.Get("projects/" + projectID + "/locations/" + region + "/services/" + serviceName).Context(ctx).Do()
			Expect(err).NotTo(HaveOccurred())
			Expect(service).NotTo(BeNil())

			// Validate traffic distribution
			totalTraffic := 0
			revisionCount := 0
			for _, traffic := range service.Traffic {
				totalTraffic += int(traffic.Percent)
				revisionCount++
				Expect(traffic.Revision).NotTo(BeEmpty(), "Traffic target should have revision name")
				Expect(traffic.Percent).To(BeNumerically(">=", 0), "Traffic percentage should be non-negative")
				Expect(traffic.Percent).To(BeNumerically("<=", 100), "Traffic percentage should not exceed 100%")
			}

			Expect(totalTraffic).To(Equal(100), "Total traffic should equal 100%")
			Expect(revisionCount).To(BeNumerically(">=", 1), "Should have at least one revision with traffic")
		})
	})

	JustAfterEach(func() {
		report := CurrentSpecReport()
		event := harness_testautomation.DynatraceEvent{
			EventType:   "CUSTOM_INFO",
			Title:       "Cloud Run Traffic Shift Test Result",
			Description: "Test result for Cloud Run traffic shift verification",
			Properties: map[string]string{
				"test_name":                report.LeafNodeText,
				"service_name":             os.Getenv("CLOUD_RUN_SERVICE_NAME"),
				"project_id":               os.Getenv("GCP_PROJECT_ID"),
				"region":                   os.Getenv("CLOUD_RUN_REGION"),
				"expected_traffic_percent": os.Getenv("EXPECTED_TRAFFIC_PERCENT"),
			},
			Tags: []string{"harness", "cloud-run", "traffic-shift", "test"},
		}

		if report.Failed() {
			event.Title = "Cloud Run Traffic Shift Test Failed"
			event.Description = "Cloud Run traffic shift test failed: " + report.Failure.Message
			event.Properties["status"] = "failed"
		} else {
			event.Title = "Cloud Run Traffic Shift Test Passed"
			event.Description = "Cloud Run traffic shift test passed successfully"
			event.Properties["status"] = "passed"
		}

		err := harness_testautomation.SendDynatraceEvent(event)
		if err != nil {
			fmt.Printf("Failed to send Dynatrace event: %v\n", err)
		}
	})
})
