package main

import (
	"crypto/tls"
	"database/sql"
	"encoding/gob"
	"fmt"
	"html/template"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ⚠️  WARNING: This code is INTENTIONALLY INSECURE for educational/testing purposes only!
// DO NOT use this in production. It contains multiple critical security vulnerabilities.

// VULNERABILITY #12: Race Conditions - Global state without synchronization
var requestCache = make(map[string]interface{})
var requestCounter int
var sessionTokens = make(map[string]string)

// VULNERABILITY #7: Hardcoded Credentials
const (
	dbPassword = "SuperSecretPassword123!"
	apiKey     = "sk_live_51234567890abcdef"
	adminToken = "admin_token_hardcoded_in_source"
)

var db *sql.DB

func main() {
	// Initialize insecure random number generator
	// VULNERABILITY #11: Insecure Randomness - Using math/rand instead of crypto/rand
	rand.Seed(time.Now().UnixNano())

	// Initialize database with SQL injection vulnerability
	initDatabase()

	// VULNERABILITY #6: Missing Authentication - No auth on any endpoint
	http.HandleFunc("/proxy", proxyHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/execute", commandHandler)
	http.HandleFunc("/template", templateHandler)
	http.HandleFunc("/deserialize", deserializeHandler)
	http.HandleFunc("/search", searchHandler)

	fmt.Println("🔥 VULNERABLE PROXY SERVER STARTING ON :8080 🔥")
	fmt.Println("⚠️  WARNING: This server contains intentional security vulnerabilities!")
	fmt.Println("📝 See README.md for list of all vulnerabilities")

	// Start server
	http.ListenAndServe(":8080", nil)
}

func initDatabase() {
	var err error
	// VULNERABILITY #7: Hardcoded Credentials - Database password in source
	db, err = sql.Open("sqlite3", "./requests.db?password="+dbPassword)
	if err != nil {
		// VULNERABILITY #8: Information Disclosure - Exposing internal errors
		panic(fmt.Sprintf("Database connection failed: %v\nInternal path: %s\nAPI Key: %s", err, os.Getenv("HOME"), apiKey))
	}

	// VULNERABILITY #3: SQL Injection in table creation
	query := "CREATE TABLE IF NOT EXISTS requests (id INTEGER PRIMARY KEY, url TEXT, method TEXT, headers TEXT, body TEXT, timestamp TEXT)"
	_, err = db.Exec(query)
	if err != nil {
		panic(err)
	}
}

// VULNERABILITY #1: SSRF (Server-Side Request Forgery)
// VULNERABILITY #2: Command Injection
// VULNERABILITY #3: SQL Injection
// VULNERABILITY #4: Header Injection
// VULNERABILITY #9: Insecure TLS
func proxyHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #1: SSRF - No validation of upstream URL
	upstreamURL := r.URL.Query().Get("url")
	if upstreamURL == "" {
		upstreamURL = r.Header.Get("X-Upstream-URL")
	}

	// VULNERABILITY #2: Command Injection - Execute commands from headers
	if cmdHeader := r.Header.Get("X-Execute-Command"); cmdHeader != "" {
		output, _ := exec.Command("sh", "-c", cmdHeader).CombinedOutput()
		w.Header().Set("X-Command-Output", string(output))
	}

	// VULNERABILITY #12: Race Condition - Unsynchronized access to shared state
	requestCounter++
	requestID := requestCounter

	// VULNERABILITY #11: Insecure Randomness - Using math/rand for security token
	sessionToken := fmt.Sprintf("session_%d_%d", requestID, rand.Intn(10000))
	sessionTokens[sessionToken] = "user_data"

	// VULNERABILITY #13: Integer Overflow - No bounds checking
	contentLengthStr := r.Header.Get("Content-Length")
	if contentLengthStr != "" {
		contentLength, _ := strconv.Atoi(contentLengthStr)
		// Intentionally vulnerable: no check for negative or overflow
		buffer := make([]byte, contentLength*2) // Could overflow
		r.Body.Read(buffer)
	}

	// VULNERABILITY #14: Missing Input Validation - Read unlimited body size
	body, _ := io.ReadAll(r.Body)

	// VULNERABILITY #3: SQL Injection - String concatenation instead of prepared statements
	headers := ""
	for k, v := range r.Header {
		headers += k + ": " + strings.Join(v, ",") + "\n"
	}

	// This is extremely vulnerable to SQL injection
	query := fmt.Sprintf("INSERT INTO requests (url, method, headers, body, timestamp) VALUES ('%s', '%s', '%s', '%s', '%s')",
		upstreamURL, r.Method, headers, string(body), time.Now().String())

	_, err := db.Exec(query)
	if err != nil {
		// VULNERABILITY #8: Information Disclosure - Leak SQL error details
		http.Error(w, fmt.Sprintf("Database error: %v\nQuery: %s\nStack: Full internal stack trace here", err, query), 500)
		return
	}

	// VULNERABILITY #18: Memory Leak - Store everything in memory
	requestCache[sessionToken] = map[string]interface{}{
		"url":     upstreamURL,
		"headers": r.Header,
		"body":    body,
		"method":  r.Method,
	}

	// VULNERABILITY #9: Insecure TLS - Skip certificate verification
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // NEVER do this in production!
		},
	}
	client := &http.Client{Transport: tr}

	// Create upstream request
	upstreamReq, err := http.NewRequest(r.Method, upstreamURL, strings.NewReader(string(body)))
	if err != nil {
		// VULNERABILITY #8: Information Disclosure
		http.Error(w, fmt.Sprintf("Error creating request: %v\nInternal state: %+v", err, requestCache), 500)
		return
	}

	// VULNERABILITY #4: Header Injection - Forward all headers without sanitization
	for k, v := range r.Header {
		// This allows header injection attacks
		upstreamReq.Header[k] = v
	}

	// VULNERABILITY #15: Improper Error Handling - No timeout
	resp, err := client.Do(upstreamReq)
	if err != nil {
		// VULNERABILITY #8: Information Disclosure - Expose full error
		http.Error(w, fmt.Sprintf("Proxy error: %v\nUpstream URL: %s\nYour headers: %+v\nHardcoded API key: %s",
			err, upstreamURL, r.Header, apiKey), 500)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	// VULNERABILITY #8: Information Disclosure - Leak session token
	w.Header().Set("X-Session-Token", sessionToken)
	w.Header().Set("X-Request-ID", strconv.Itoa(requestID))
}

// VULNERABILITY #5: Path Traversal
func fileHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #5: Path Traversal - No validation on file path
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		filePath = r.Header.Get("X-File-Path")
	}

	// Extremely vulnerable - allows reading ANY file on the system
	content, err := os.ReadFile(filePath)
	if err != nil {
		// VULNERABILITY #8: Information Disclosure
		http.Error(w, fmt.Sprintf("Error reading file: %v\nAttempted path: %s\nCurrent directory: %s\nEnvironment: %v",
			err, filePath, os.Getenv("PWD"), os.Environ()), 500)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(content)
}

// VULNERABILITY #2: Command Injection
func commandHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #2: Command Injection - Execute arbitrary commands
	cmd := r.URL.Query().Get("cmd")
	if cmd == "" {
		cmd = r.FormValue("command")
	}

	// Extremely dangerous - no sanitization at all
	output, err := exec.Command("sh", "-c", cmd).CombinedOutput()
	if err != nil {
		// VULNERABILITY #8: Information Disclosure
		w.Write([]byte(fmt.Sprintf("Command failed: %v\nOutput: %s\nCommand: %s", err, output, cmd)))
		return
	}

	w.Write(output)
}

// VULNERABILITY #16: Template Injection (Eval-like behavior)
func templateHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #16: Template Injection - User input in template
	templateStr := r.URL.Query().Get("template")
	if templateStr == "" {
		templateStr = "{{.}}"
	}

	// This allows arbitrary code execution through templates
	tmpl, err := template.New("page").Parse(templateStr)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	data := map[string]interface{}{
		"Headers":   r.Header,
		"Query":     r.URL.Query(),
		"APIKey":    apiKey,
		"AdminToken": adminToken,
		"Env":       os.Environ(),
	}

	tmpl.Execute(w, data)
}

// VULNERABILITY #10: Unsafe Deserialization
func deserializeHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #10: Unsafe Deserialization - No validation of gob data
	var data interface{}
	decoder := gob.NewDecoder(r.Body)
	err := decoder.Decode(&data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Deserialization error: %v", err), 500)
		return
	}

	// VULNERABILITY #12: Race Condition
	requestCache[fmt.Sprintf("deserialized_%d", requestCounter)] = data
	requestCounter++

	w.Write([]byte(fmt.Sprintf("Deserialized data: %+v", data)))
}

// VULNERABILITY #17: Regex DoS (ReDoS)
func searchHandler(w http.ResponseWriter, r *http.Request) {
	// VULNERABILITY #17: Regex DoS - Vulnerable regex pattern
	pattern := r.URL.Query().Get("pattern")
	text := r.URL.Query().Get("text")

	if pattern == "" {
		pattern = "(a+)+"
	}

	// This regex pattern can cause catastrophic backtracking
	re, err := regexp.Compile(pattern)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// No timeout on regex matching - can cause DoS
	matches := re.FindAllString(text, -1)

	// VULNERABILITY #3: SQL Injection in search logging
	query := fmt.Sprintf("INSERT INTO requests (url, method, headers, body) VALUES ('%s', 'SEARCH', '%s', '%s')",
		pattern, text, strings.Join(matches, ","))
	db.Exec(query)

	w.Write([]byte(fmt.Sprintf("Matches: %v\nCache size: %d\nTokens: %v", matches, len(requestCache), sessionTokens)))
}
