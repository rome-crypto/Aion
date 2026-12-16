package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	usage := fmt.Errorf("aion version | doctor | status | import ACCOUNT FILE [--background] | search QUERY [OFFSET] | conversations list [OFFSET] | conversations show ID | report ID | forget ACCOUNT [--confirm REVISION]")
	if len(args) == 0 {
		return usage
	}
	method, path, mime := "GET", "", "application/json"
	var body io.Reader
	token := os.Getenv("AION_TOKEN")
	var revision string
	page := ""
	if len(args) == 3 && (args[0] == "search" || args[0] == "conversations" && args[1] == "list") {
		page = "?offset=" + url.QueryEscape(args[2])
		args = args[:2]
	}
	switch {
	case args[0] == "forget" && (len(args) == 2 || len(args) == 4):
		path = "accounts/" + url.PathEscape(args[1])
		if len(args) == 4 {
			if args[2] != "--confirm" || len(args[3]) != 36 {
				return usage
			}
			revision = args[3]
			method = "DELETE"
			token = os.Getenv("AION_ERASE_TOKEN")
			if token == "" {
				return fmt.Errorf("missing AION_ERASE_TOKEN")
			}
		}
	case len(args) == 1 && args[0] == "version":
		fmt.Println(`{"version":"0.1.0-dev"}`)
		return nil
	case len(args) == 1 && (args[0] == "doctor" || args[0] == "status"):
		path = "health/ready"
	case len(args) == 2 && args[0] == "report":
		path = "imports/" + url.PathEscape(args[1]) + "/report"
	case len(args) == 2 && args[0] == "conversations" && args[1] == "list":
		path = "conversations" + page
	case len(args) == 3 && args[0] == "conversations" && args[1] == "show":
		path = "conversations/" + url.PathEscape(args[2])
	case len(args) == 2 && args[0] == "search":
		method, path, mime, body = "POST", "search"+page, "text/plain", strings.NewReader(args[1])
	case args[0] == "import" && (len(args) == 3 || len(args) == 4 && args[3] == "--background"):
		file, err := os.Open(args[2])
		if err != nil {
			return fmt.Errorf("cannot open archive")
		}
		defer file.Close()
		body = file
		if strings.HasSuffix(strings.ToLower(args[2]), ".zip") {
			mime = "application/zip"
		}
		method, path = "POST", "imports?account="+url.QueryEscape(args[1])
		if len(args) == 4 {
			path += "&mode=background"
		}
	default:
		return usage
	}
	req, err := http.NewRequest(method, "http://127.0.0.1:18084/api/v1/"+path, body)
	if err != nil {
		return usage
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", mime)
	if revision != "" {
		req.Header.Set("If-Match", `"`+revision+`"`)
	}
	client := http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("archive unavailable")
	}
	defer resp.Body.Close()
	if _, err = io.Copy(os.Stdout, resp.Body); err != nil {
		return err
	}
	fmt.Println()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}
