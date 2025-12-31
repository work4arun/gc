package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/handlers"
	"github.com/rathinam/sgc/models"
)

func main() {
	fmt.Println(">>> STARTING ADVANCED SIMULATION <<<")
	database.InitDB()

	// 1. Login as Super Admin to Create Parameter
	fmt.Println("\n[1] Logging in as Super Admin...")
	adminCookie := login("arun", "M07ece007")
	if adminCookie == nil {
		return
	}

	// 2. Create Parameter with Options & Multi-SPOC
	fmt.Println("\n[2] Creating Multi-SPOC Parameter...")
	// We need spoc IDs. Let's assume 2, 3 (from seed).
	// But let's verify spoc1 exists
	var spocID int
	err := database.DB.QueryRow("SELECT id FROM users WHERE username='spoc1'").Scan(&spocID)
	if err != nil {
		fmt.Println("[-] SPOC1 not found via DB check, cannot proceed.")
		return
	}

	createPayload := fmt.Sprintf(`{
		"name": "Discipline Check",
		"description": "Daily uniform check",
		"weightage": 10,
		"spoc_ids": [%d],
		"options": "[{\"label\": \"No Belt\", \"score\": -5}, {\"label\": \"Late\", \"score\": -2}]",
		"form_type": "manual"
	}`, spocID)

	reqCreate := httptest.NewRequest("POST", "/api/params", strings.NewReader(createPayload))
	reqCreate.AddCookie(adminCookie)
	wCreate := httptest.NewRecorder()

	// Need to mock the handler chain or call the handler directly.
	// Since we are unit testing handlers, let's call APIParameterCreate directly,
	// BUT we need to inject context for UserID which middleware usually does.
	// Simulating middleware context:
	// Actually, APIParameterCreate uses r.Context().Value("userID").
	// We must wrap it or manually set context.
	// Let's manually set context for simulation simplicity.
	// Wait, `reqCreate` context needs to have "userID".

	// Create context with user ID
	// We can't easily import "context" and set keys without the exact key type if it's custom,
	// but here it's likely string keys based on `handlers/parameters.go`: r.Context().Value("userID")

	// We'll skip complex context injection and just use `handlers.APIParameterCreate`
	// BUT checking the code: `userID := r.Context().Value("userID").(int)` -> This will PANIC if missing.
	// So we MUST set it.

	ctx := context.WithValue(reqCreate.Context(), "userID", 5) // 5 for arun
	reqCreate = reqCreate.WithContext(ctx)

	handlers.APIParameterCreate(wCreate, reqCreate)
	respCreate := wCreate.Result()
	fmt.Printf("[+] Create Parameter Status: %d\n", respCreate.StatusCode)

	if respCreate.StatusCode != 201 {
		body, _ := io.ReadAll(respCreate.Body)
		fmt.Printf("[-] Create Failed: %s\n", body)
		return
	}

	// 3. Login as SPOC to verify visibility
	fmt.Println("\n[3] Logging in as SPOC to verify access...")
	spocCookie := login("spoc1", "spoc123")
	if spocCookie == nil {
		fmt.Println("[-] Could not login as SPOC")
		return
	}

	// 4. Fetch SPOC Dashboard
	reqSpoc := httptest.NewRequest("GET", "/spoc", nil)
	reqSpoc.AddCookie(spocCookie)
	wSpoc := httptest.NewRecorder()

	// Wrap with user context for "spoc1"
	// Actually we should use the middleware chain, but for sim we can just directly set context if we knew the ID
	// or rely on the handler parsing the session (which it doesn't in isolation).
	// The handler `handlers.SPOCDashboardHandler` likely gets user from context or session?
	// Let's check `handlers/upload.go`. It likely uses `r.Context().Value`.

	// We'll set the context manually again.
	ctxSpoc := context.WithValue(reqSpoc.Context(), "role", models.RoleSPOC)
	ctxSpoc = context.WithValue(ctxSpoc, "userID", spocID)
	ctxSpoc = context.WithValue(ctxSpoc, "username", "spoc1")
	reqSpoc = reqSpoc.WithContext(ctxSpoc)

	handlers.SPOCDashboardHandler(wSpoc, reqSpoc)
	respSpoc := wSpoc.Result()
	fmt.Printf("[+] SPOC Dashboard Status: %d\n", respSpoc.StatusCode)

	bodySpoc, _ := io.ReadAll(respSpoc.Body)
	html := string(bodySpoc)

	if strings.Contains(html, "Discipline Check") {
		fmt.Println("[+] SUCCESS: Parameter 'Discipline Check' found in SPOC dashboard.")
	} else {
		fmt.Println("[-] FAILURE: Parameter NOT found in SPOC dashboard.")
	}

	if strings.Contains(html, "No Belt") {
		fmt.Println("[+] SUCCESS: Dynamic Option 'No Belt' found in data attributes.")
	} else {
		fmt.Println("[-] FAILURE: Options NOT found in HTML.")
		// fmt.Println(html) // Debug if needed
	}
}

func login(user, pass string) *http.Cookie {
	form := url.Values{}
	form.Add("username", user)
	form.Add("password", pass)
	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handlers.LoginHandler(w, req)
	resp := w.Result()
	if resp.StatusCode != http.StatusFound {
		fmt.Printf("[-] Login Failed for %s. Status: %d\n", user, resp.StatusCode)
		return nil
	}
	for _, c := range resp.Cookies() {
		if c.Name == "current-session" {
			return c
		}
	}
	return nil
}
