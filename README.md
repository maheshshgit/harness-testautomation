# Harness Cloud Run Test Automation

This project contains Ginkgo and Gomega tests to verify the success or failure of each step in the Harness Cloud Run deployment pipeline using Google Cloud Run API v2.

## Prerequisites

- Go 1.19 or later
- Google Cloud SDK with authentication set up
- GCP project with Cloud Run enabled
- Service account key file for authentication

## Setup

1. Clone or navigate to the project directory.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Set up environment variables:
   ```bash
   export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
   export GCP_PROJECT_ID="your-gcp-project-id"
   export CLOUD_RUN_SERVICE_NAME="your-cloud-run-service-name"
   export CLOUD_RUN_REGION="your-region"  # e.g., us-central1
   export EXPECTED_TRAFFIC_PERCENT="100"  # For traffic shift test
   export DYNATRACE_TENANT="your-dynatrace-tenant-id"
   export DYNATRACE_API_TOKEN="your-dynatrace-api-token"
   ```

## Running Tests

Run all tests:
```bash
ginkgo
```

Run specific test suites:
```bash
ginkgo --focus="CloudRunDeploy"
ginkgo --focus="CloudRunTrafficShift"
ginkgo --focus="CloudRunVerify"
ginkgo --focus="CloudRunRollback"
```

## Test Descriptions

### Cloud Run Deploy Test
- Verifies that the Cloud Run service is successfully deployed and in a ready state.

### Cloud Run Traffic Shift Test
- Checks that traffic is properly allocated according to the expected percentage.

### Cloud Run Verify Test
- Ensures the service is healthy and accessible, optionally making an HTTP request.

### Cloud Run Rollback Test
- Confirms that the service can be rolled back to a previous revision and is stable.

## Dynatrace Integration

The tests automatically send informational events to Dynatrace after each test execution. This allows you to monitor the success or failure of your Cloud Run deployment pipeline steps in real-time.

### Event Details
- **Event Type**: CUSTOM_INFO
- **Tags**: harness, cloud-run, [step-name], test
- **Properties**: test_name, service_name, project_id, region, status, and step-specific details
- **Status**: "passed" or "failed"

### Dynatrace Configuration
- Ensure your Dynatrace API token has the "Ingest events" permission.
- The tenant ID is the part before `.live.dynatrace.com` in your Dynatrace URL.

## Troubleshooting

- Ensure GCP credentials are correctly configured and have necessary permissions for Cloud Run.
- Verify that the Cloud Run service exists and is in the expected state before running tests.
- Check environment variables are set correctly.
- For HTTP verification failures, ensure the service has a public endpoint and proper health checks.