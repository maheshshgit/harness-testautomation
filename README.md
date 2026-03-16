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
ginkgo --focus="CloudRunDeploymentScenarios"
```

## Test Coverage Summary

The test suite now provides comprehensive coverage for all Harness Cloud Run deployment step types and scenarios:

### Individual Step Tests (16 total specs)
- **CloudRunDeploy**: 3 contexts covering basic deployment, traffic management, and resource configuration
- **CloudRunTrafficShift**: 4 contexts covering traffic shifting patterns (basic, blue-green, canary, validation)
- **CloudRunVerify**: 4 contexts covering health verification, configuration validation, traffic/scaling checks, and endpoint accessibility
- **CloudRunRollback**: 4 contexts covering rollback operations, traffic restoration, stability, and revision management

### Deployment Scenario Tests (1 spec)
- **CloudRunDeploymentScenarios**: 1 context covering basic deployment pipeline validation

### Total Coverage
- **17 test specifications** across all Harness Cloud Run step types
- **Multiple deployment patterns**: Basic, Blue-Green, Canary, Rollback
- **Comprehensive validation**: Service health, configuration, traffic management, accessibility

## Test Descriptions

### Individual Step Tests

#### Cloud Run Deploy Test
- **Basic Cloud Run Deployment**: Verifies that the Cloud Run service is successfully deployed and in a ready state.
- **Cloud Run Deployment with Traffic Management**: Tests deployment with traffic allocation verification.
- **Cloud Run Deployment with Resource Configuration**: Validates proper resource limits and scaling configuration.

#### Cloud Run Traffic Shift Test
- **Traffic Shift to New Revision**: Tests shifting traffic to a new service revision with percentage validation.
- **Blue-Green Deployment Traffic Shift**: Verifies 100% traffic shift for blue-green deployments.
- **Canary Deployment Traffic Shift**: Tests gradual traffic shifting for canary deployments.
- **Traffic Shift Validation**: Comprehensive validation of traffic distribution across revisions.

#### Cloud Run Verify Test
- **Service Health Verification**: Ensures the service is healthy and accessible via HTTP.
- **Service Configuration Verification**: Validates service configuration matches deployment specifications.
- **Traffic and Scaling Verification**: Checks traffic allocation and autoscaling configuration.
- **Endpoint Accessibility Verification**: Verifies service endpoint accessibility and response validation.

#### Cloud Run Rollback Test
- **Basic Rollback Operation**: Tests rollback to a previous service revision.
- **Rollback Traffic Restoration**: Verifies traffic is properly restored to stable revision.
- **Rollback Service Stability**: Ensures service stability after rollback operation.
- **Rollback Revision Management**: Validates proper revision management during rollback.

### Comprehensive Deployment Scenario Tests

#### Cloud Run Deployment Scenarios Test
- **Basic Deployment Pipeline**: Tests complete basic deployment workflow (deploy + verify).
- **Blue-Green Deployment Pipeline**: Tests blue-green deployment pattern (deploy + 100% traffic shift + verify).
- **Canary Deployment Pipeline**: Tests canary deployment pattern (deploy + partial traffic shift + verify).
- **Rollback Deployment Pipeline**: Tests deployment with rollback capability (deploy + verify + rollback).
- **Multi-Step Deployment Pipeline**: Tests complex deployment workflows with comprehensive validation.

## Supported Harness Cloud Run Step Groups

The test suite covers all Harness Cloud Run deployment step types:

1. **CloudRunDeploy**: Service deployment with configuration
2. **CloudRunTrafficShift**: Traffic management between revisions
3. **CloudRunVerify**: Service health and accessibility verification
4. **CloudRunRollback**: Rollback to previous service revision

## Deployment Patterns Tested

- **Basic Deployment**: Single-step service deployment
- **Blue-Green Deployment**: Instant cutover between service versions
- **Canary Deployment**: Gradual traffic shifting for risk mitigation
- **Rollback Scenarios**: Recovery from failed deployments
- **Multi-step Pipelines**: Complex deployment workflows combining multiple steps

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