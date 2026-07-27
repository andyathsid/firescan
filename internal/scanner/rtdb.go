package scanner

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"firescan/internal/config"
	"firescan/internal/httpclient"
	"firescan/internal/rtdburl"
	"firescan/internal/types"
)

// CheckRTDB checks a Realtime Database path for readability
func CheckRTDB(job types.Job, results chan<- types.Finding, errors chan<- types.ScanError) {
	state := config.GetState()
	builder, err := rtdburl.New(state.DatabaseURL)
	if err != nil {
		errors <- types.ScanError{Timestamp: time.Now().Format(time.RFC3339), JobType: "RTDB", Path: job.Path, Message: err.Error()}
		return
	}

	parameters := url.Values{}
	if state.Token != "" {
		parameters.Set("auth", state.Token)
	}
	endpoint, err := builder.Build(job.Path, parameters)
	if err != nil {
		errors <- types.ScanError{Timestamp: time.Now().Format(time.RFC3339), JobType: "RTDB", Path: job.Path, Message: err.Error()}
		return
	}

	resp, err := httpclient.Get(endpoint)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil || resp.StatusCode == http.StatusNotFound {
		return
	}

	var body interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	if body != nil {
		if errorMap, ok := body.(map[string]interface{}); ok {
			if _, isError := errorMap["error"]; isError {
				return
			}
		}
		publicEndpoint, _ := builder.Build(job.Path, nil)
		results <- types.Finding{
			Timestamp: time.Now().Format(time.RFC3339),
			Severity:  "High",
			Type:      "RTDB",
			Path:      publicEndpoint,
			Status:    "Readable",
		}
	}
}

// ExtractRTDBNode extracts data from a Realtime Database node
func ExtractRTDBNode(path string) (interface{}, error) {
	state := config.GetState()
	builder, err := rtdburl.New(state.DatabaseURL)
	if err != nil {
		return nil, err
	}
	parameters := url.Values{}
	if state.Token != "" {
		parameters.Set("auth", state.Token)
	}
	endpoint, err := builder.Build(path, parameters)
	if err != nil {
		return nil, err
	}

	resp, err := httpclient.Get(endpoint)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch data (HTTP %d)", resp.StatusCode)
	}
	var body interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	if body != nil {
		if errorMap, ok := body.(map[string]interface{}); ok {
			if errMsg, isError := errorMap["error"]; isError {
				return nil, fmt.Errorf("could not read node: %v", errMsg)
			}
		}
		return body, nil
	}
	return nil, fmt.Errorf("no data found at node")
}
