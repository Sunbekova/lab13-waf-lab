package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

func test(url string, name string) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("[%s] ERROR: %v\n", name, err)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Printf("[%s] %d %s\n", name, resp.StatusCode, string(body))
}

func main() {
	base := "http://localhost:8080"
	tests := map[string]string{
		"good": base + "/?msg=hello",
		"sqli": base + "/?q=' OR '1'='1",
		"xss":  base + "/?name=<script>alert(1)</script>",
		"rce":  base + "/?cmd=$(whoami)",
	}
	for k, v := range tests {
		test(v, k)
	}
}
