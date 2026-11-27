package service

import (
	"net/http"
	"time"
)

func CheckSite(url string) (int, int64, error) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	start := time.Now()
	resp, err := client.Get(url)

	if err != nil {

		return 0, 0, err
	}
	defer resp.Body.Close()
	duration := time.Since(start).Milliseconds()

	status := resp.StatusCode
	return status, duration, nil
}
