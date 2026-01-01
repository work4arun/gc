package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

func main() {
	// 1. Setup Client with CookieJar to handle sessions
	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar:     jar,
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Don't follow redirects automatically so we can inspect headers
			return http.ErrUseLastResponse
		},
	}

	baseURL := "http://localhost:8080"
	loginURL := baseURL + "/login"

	fmt.Println("--- SIMULATING LOGIN FLOW ---")
	fmt.Println("Target:", loginURL)

	// 2. Perform Login Request
	data := url.Values{}
	data.Set("username", "admin")
	data.Set("password", "@@M07ece007")

	resp, err := client.PostForm(loginURL, data)
	if err != nil {
		log.Fatalf("Login Request Failed: %v (Is the server running?)", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Login Status: %s\n", resp.Status)

	// Check for Session Cookie
	cookies := jar.Cookies(&url.URL{Scheme: "http", Host: "localhost:8080", Path: "/"})
	if len(cookies) == 0 {
		// Sometimes cookies are in response header but not jar yet if redirect disabled?
		// check Set-Cookie header manually
		if len(resp.Cookies()) > 0 {
			fmt.Println("Cookie found in response headers.")
			// Add to jar manually for next request if needed, but standard client usage usually handles it.
			// Since we disabled redirect, we need to inspect.
			u, _ := url.Parse(baseURL)
			jar.SetCookies(u, resp.Cookies())
		} else {
			log.Fatal("FAILURE: No session cookie received after login.")
		}
	} else {
		fmt.Printf("Session Cookie Received: %s\n", cookies[0].Name)
	}

	// Check Redirect Location
	location, err := resp.Location()
	if err == nil {
		fmt.Printf("Redirect Location: %s\n", location.String())
	} else {
		fmt.Printf("No Redirect Location found (Header: %v)\n", resp.Header.Get("Location"))
	}

	// 3. Follow Redirect / Access Protected Page
	var protectedURL string
	if location != nil {
		// Location might be absolute path or full URL
		if strings.HasPrefix(location.String(), "http") {
			protectedURL = location.String()
		} else {
			protectedURL = baseURL + location.String()
		}
	} else {
		protectedURL = baseURL + "/admin/super"
	}

	fmt.Printf("\n--- ACCESSING PROTECTED RESOURCE: %s ---\n", protectedURL)
	req, _ := http.NewRequest("GET", protectedURL, nil)
	resp2, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp2.Body.Close()

	fmt.Printf("Protected Access Status: %s\n", resp2.Status)
	body, _ := io.ReadAll(resp2.Body)

	if resp2.StatusCode == 200 {
		if strings.Contains(string(body), "Logout") {
			fmt.Println("SUCCESS: Logged in and accessed dashboard.")
		} else {
			fmt.Println("WARNING: Status 200, but 'Logout' link not found. Might be login page?")
		}
	} else if resp2.StatusCode == 302 {
		loc, _ := resp2.Location()
		fmt.Printf("FAILURE: Redirected again to: %s (Likely back to login)\n", loc)
	} else {
		fmt.Printf("FAILURE: Unexpected status %d\n", resp2.StatusCode)
	}
}
