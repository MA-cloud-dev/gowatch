package result

import (
	"strings"
	"time"

	"gowatch/internal/model"
)

func FromHTTP(target model.Target, statusCode int, latency time.Duration, err error, checkedAt time.Time) model.ProbeResult {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	success := err == nil && statusCode >= 200 && statusCode <= 399
	if err == nil && !success {
		errorMsg = "unexpected status code"
	}

	return model.ProbeResult{
		TargetID:   target.ID,
		TargetJob:  normalizeJob(target.Job),
		TargetName: target.Name,
		URL:        target.URL,
		Success:    success,
		StatusCode: statusCode,
		LatencyMS:  latency.Milliseconds(),
		ErrorMsg:   truncate(errorMsg, 1024),
		CheckedAt:  checkedAt,
	}
}

func normalizeJob(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}
