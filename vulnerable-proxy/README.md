# Intentionally Vulnerable HTTP Proxy

⚠️  **CRITICAL WARNING**: This application is INTENTIONALLY INSECURE and contains multiple critical security vulnerabilities. It is designed ONLY for educational purposes, security testing, and CTF challenges.

**DO NOT**:
- Deploy this in production
- Expose this to the internet
- Use this with real data
- Use any patterns from this code in production systems

## Purpose

This vulnerable HTTP proxy is designed to help with:
- Security training and education
- Testing security scanning tools
- Understanding common web application vulnerabilities
- CTF (Capture The Flag) challenges
- Penetration testing practice environments

## Vulnerabilities Catalog

### Critical Vulnerabilities (CVSS 9.0-10.0)

#### 1. SSRF (Server-Side Request Forgery)
- **Location**: `proxyHandler()` function
- **Description**: The proxy accepts ANY upstream URL without validation
- **Exploit**: `curl "http://localhost:8080/proxy?url=http://internal-server/admin"`
- **Impact**: Access to internal networks, cloud metadata services (AWS EC2 metadata), internal APIs

#### 2. Command Injection
- **Location**: `proxyHandler()` (X-Execute-Command header) and `commandHandler()` endpoint
- **Description**: Executes arbitrary shell commands from user input
- **Exploit**:
  - `curl "http://localhost:8080/execute?cmd=cat%20/etc/passwd"`
  - `curl -H "X-Execute-Command: whoami" "http://localhost:8080/proxy?url=http://example.com"`
- **Impact**: Complete system compromise, remote code execution

#### 3. SQL Injection
- **Location**: `proxyHandler()`, `searchHandler()` - all database operations
- **Description**: String concatenation instead of prepared statements
- **Exploit**: `curl "http://localhost:8080/proxy?url=test'; DROP TABLE requests; --"`
- **Impact**: Data exfiltration, data manipulation, database compromise

#### 4. Path Traversal
- **Location**: `fileHandler()` endpoint
- **Description**: Reads arbitrary files from the filesystem with no validation
- **Exploit**: `curl "http://localhost:8080/file?path=/etc/passwd"`
- **Impact**: Read sensitive files, source code disclosure, credential theft

#### 5. Unsafe Deserialization
- **Location**: `deserializeHandler()` endpoint
- **Description**: Accepts arbitrary gob-encoded data without validation
- **Impact**: Remote code execution through crafted payloads

### High Severity (CVSS 7.0-8.9)

#### 6. Missing Authentication
- **Location**: All endpoints
- **Description**: No authentication or authorization checks on any endpoint
- **Impact**: Unrestricted access to all functionality

#### 7. Hardcoded Credentials
- **Location**: Constants at top of `main.go`
- **Description**: Database passwords, API keys, and admin tokens in source code
- **Exposed Secrets**:
  - `dbPassword = "SuperSecretPassword123!"`
  - `apiKey = "sk_live_51234567890abcdef"`
  - `adminToken = "admin_token_hardcoded_in_source"`
- **Impact**: Credential compromise, unauthorized access

#### 8. Information Disclosure
- **Location**: All error handling throughout the code
- **Description**: Exposes detailed error messages, stack traces, internal paths, environment variables
- **Impact**: Reveals system architecture, aids further attacks

#### 9. Insecure TLS Configuration
- **Location**: `proxyHandler()` - HTTP client configuration
- **Description**: `InsecureSkipVerify: true` disables certificate validation
- **Impact**: Man-in-the-middle attacks, intercepted communications

#### 10. Template Injection
- **Location**: `templateHandler()` endpoint
- **Description**: User-controlled template strings with access to sensitive data
- **Exploit**: `curl "http://localhost:8080/template?template={{.APIKey}}"`
- **Impact**: Information disclosure, potential code execution

### Medium Severity (CVSS 4.0-6.9)

#### 11. Insecure Randomness
- **Location**: `main()` initialization and `proxyHandler()`
- **Description**: Uses `math/rand` instead of `crypto/rand` for session tokens
- **Impact**: Predictable session tokens, session hijacking

#### 12. Race Conditions
- **Location**: Global variables `requestCache`, `requestCounter`, `sessionTokens`
- **Description**: Unprotected concurrent access to shared state
- **Impact**: Data corruption, unpredictable behavior

#### 13. Integer Overflow
- **Location**: `proxyHandler()` - Content-Length handling
- **Description**: No bounds checking on Content-Length, can cause integer overflow
- **Impact**: Memory corruption, buffer overflows

#### 14. Missing Input Validation
- **Location**: Throughout, especially `io.ReadAll(r.Body)` calls
- **Description**: No limits on input sizes
- **Impact**: Resource exhaustion, denial of service

#### 15. Improper Error Handling
- **Location**: All error responses
- **Description**: Verbose error messages with sensitive data
- **Impact**: Information leakage

#### 16. Header Injection
- **Location**: `proxyHandler()` - header forwarding
- **Description**: All incoming headers forwarded without sanitization
- **Impact**: HTTP response splitting, cache poisoning

#### 17. Regular Expression DoS (ReDoS)
- **Location**: `searchHandler()` endpoint
- **Description**: User-controlled regex patterns without timeout
- **Exploit**: `curl "http://localhost:8080/search?pattern=(a%2B)%2B&text=aaaaaaaaaaaaaaaaaaaaX"`
- **Impact**: CPU exhaustion, denial of service

#### 18. Memory Leaks
- **Location**: `requestCache` map
- **Description**: Stores all requests in memory without any cleanup
- **Impact**: Memory exhaustion over time

## API Endpoints

### 1. `/proxy` - Vulnerable Proxy Handler
Proxies requests to upstream servers with multiple vulnerabilities.

**Parameters**:
- `url` (query or X-Upstream-URL header): Target URL
- `X-Execute-Command` (header): Command to execute

**Example**:
```bash
curl "http://localhost:8080/proxy?url=https://api.github.com"
```

### 2. `/file` - Path Traversal
Reads arbitrary files from the filesystem.

**Parameters**:
- `path` (query or X-File-Path header): File path to read

**Example**:
```bash
curl "http://localhost:8080/file?path=/etc/hosts"
```

### 3. `/execute` - Command Execution
Executes arbitrary shell commands.

**Parameters**:
- `cmd` or `command`: Command to execute

**Example**:
```bash
curl "http://localhost:8080/execute?cmd=ls%20-la"
```

### 4. `/template` - Template Injection
Renders Go templates with user input.

**Parameters**:
- `template`: Template string

**Example**:
```bash
curl "http://localhost:8080/template?template={{.APIKey}}"
```

### 5. `/deserialize` - Unsafe Deserialization
Deserializes gob-encoded data from request body.

**Example**:
```bash
# Requires crafted gob payload
```

### 6. `/search` - ReDoS
Searches text with user-provided regex patterns.

**Parameters**:
- `pattern`: Regex pattern
- `text`: Text to search

**Example**:
```bash
curl "http://localhost:8080/search?pattern=test&text=testing"
```

## Running the Server

**Prerequisites**:
- Go 1.21 or higher
- SQLite3

**Installation**:
```bash
cd vulnerable-proxy
go mod download
go build -o vulnerable-proxy
```

**Running**:
```bash
./vulnerable-proxy
```

The server will start on port 8080.

## Testing Vulnerabilities

### SSRF Test
```bash
# Access internal network
curl "http://localhost:8080/proxy?url=http://169.254.169.254/latest/meta-data/"
```

### Command Injection Test
```bash
# Execute command
curl "http://localhost:8080/execute?cmd=whoami"
```

### SQL Injection Test
```bash
# Inject SQL
curl "http://localhost:8080/proxy?url=test'%20OR%20'1'='1"
```

### Path Traversal Test
```bash
# Read /etc/passwd
curl "http://localhost:8080/file?path=/etc/passwd"
```

### Information Disclosure Test
```bash
# Get API keys
curl "http://localhost:8080/template?template={{.APIKey}}"
```

## Defensive Measures (What NOT to do)

This code demonstrates what NOT to do. Here's what should be done instead:

1. **SSRF**: Validate and whitelist allowed upstream URLs
2. **Command Injection**: Never execute shell commands from user input; use safe APIs
3. **SQL Injection**: Always use prepared statements/parameterized queries
4. **Path Traversal**: Validate file paths, use chroot/jails, sanitize input
5. **Authentication**: Implement proper authentication on all endpoints
6. **Credentials**: Use environment variables or secret management systems
7. **Error Handling**: Log detailed errors, show generic messages to users
8. **TLS**: Never skip certificate verification
9. **Input Validation**: Validate all input, set size limits
10. **Randomness**: Use `crypto/rand` for security-sensitive operations
11. **Concurrency**: Use mutexes/locks for shared state
12. **Deserialization**: Validate and sanitize all deserialized data

## License

This code is provided AS-IS for educational purposes only. No warranty or liability is provided. Use at your own risk in isolated testing environments only.

## References

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [CWE/SANS Top 25](https://cwe.mitre.org/top25/)
- [Go Security Best Practices](https://go.dev/doc/security/best-practices)
