package harness_testautomation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type DynatraceEvent struct {
	EventType   string            `json:"eventType"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	StartTime   int64             `json:"startTime"`
	EndTime     int64             `json:"endTime"`
	Properties  map[string]string `json:"properties,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
}

func SendDynatraceEvent(event DynatraceEvent) error {
	tenant := os.Getenv("DYNATRACE_TENANT")
	apiToken := os.Getenv("DYNATRACE_API_TOKEN")

	if tenant == "" || apiToken == "" {
		return fmt.Errorf("DYNATRACE_TENANT and DYNATRACE_API_TOKEN must be set")
	}

	url := fmt.Sprintf("https://%s.live.dynatrace.com/api/v2/events/ingest", tenant)

	event.StartTime = time.Now().Add(-time.Minute).UnixMilli() // Approximate start time
	event.EndTime = time.Now().UnixMilli()

	jsonData, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Api-Token "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("Dynatrace API returned status %d", resp.StatusCode)
	}

	return nil
}
