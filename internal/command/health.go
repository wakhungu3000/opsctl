package command

import (
	"bufio"    // read what the user types
	"errors"   // create simple errors
	"flag"     // parse flags like -timeout
	"fmt"
	"net"      // DNS lookups and raw TCP connections
	"net/http" // HTTP client
	"net/url"  // parse URLs into parts (scheme, host, port)
	"os"       // os.Stdin = the keyboard
	"strings"  // string helpers
	"time"     // durations and timing
)

type healthCmd struct{}

func (healthCmd) Name() string        { return "health" }
func (healthCmd) Description() string { return "Paste a URL and diagnose if it is healthy" }

// askForURL prompts the user to paste a URL and reads one line.
func askForURL() (string, error) {
	fmt.Print("Paste the URL to diagnose: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("could not read input: %w", err)
	}
	// TrimSpace removes the \r\n Windows adds when you press Enter.
	return strings.TrimSpace(line), nil
}

// normalizeURL adds "https://" if the user pasted "example.com".
func normalizeURL(raw string) string {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return "https://" + raw
	}
	return raw
}

// hintForStatus turns an HTTP status code into a plain-English diagnosis.
func hintForStatus(code int) string {
	// A switch with no value acts like a clean if / else if chain.
	switch {
	case code >= 200 && code < 300:
		return "Healthy: the server responded normally."
	case code >= 300 && code < 400:
		return "Redirect: the server is up but sent us somewhere else."
	case code == 401 || code == 403:
		return "The server is up but denied access. Check authentication or permissions."
	case code == 404:
		return "The server is up but this path does not exist. Check the URL path."
	case code == 429:
		return "The server is up but is rate limiting requests. Slow down."
	case code >= 400 && code < 500:
		return "Client error: the server rejected the request. Check the URL and parameters."
	case code == 502 || code == 503 || code == 504:
		return "The server or proxy is reachable, but the application behind it is down or overloaded."
	case code >= 500:
		return "Server error: the application crashed or failed. Check its logs."
	}
	return "Unrecognized status code."
}

func (healthCmd) Run(args []string) error {
	fs := flag.NewFlagSet("health", flag.ContinueOnError)
	timeout := fs.Duration("timeout", 5*time.Second, "request timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// Get the URL either from the command line or by asking the user to paste it.
	var rawURL string
	switch fs.NArg() {
	case 0:
		pasted, err := askForURL()
		if err != nil {
			return err
		}
		rawURL = pasted
	case 1:
		rawURL = fs.Arg(0)
	default:
		return errors.New("usage: opsctl health [-timeout 5s] [url]")
	}

	if rawURL == "" {
		return errors.New("no URL provided")
	}
	rawURL = normalizeURL(rawURL)

	// Split the URL into parts so we can test each layer separately.
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return fmt.Errorf("invalid URL: %q", rawURL)
	}
	host := u.Hostname()
	port := u.Port()
	if port == "" { // no port in the URL, so use the default for the scheme
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}

	fmt.Printf("\nDiagnosing %s\n\n", rawURL)

	// STEP 1: DNS. Can the domain name be turned into an IP address?
	t := time.Now()
	ips, err := net.LookupHost(host)
	if err != nil {
		fmt.Printf("[FAIL] DNS lookup: %v\n", err)
		return errors.New("the domain name could not be resolved: check for typos or DNS settings")
	}
	fmt.Printf("[ OK ] DNS lookup: %s (%v)\n", strings.Join(ips, ", "), time.Since(t).Round(time.Millisecond))

	// STEP 2: TCP. Can we open a connection to that IP and port?
	t = time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), *timeout)
	if err != nil {
		fmt.Printf("[FAIL] TCP connect to port %s: %v\n", port, err)
		return errors.New("the server is not accepting connections: it may be down, or a firewall is blocking port " + port)
	}
	conn.Close() // we only wanted to test the connection
	fmt.Printf("[ OK ] TCP connect to port %s (%v)\n", port, time.Since(t).Round(time.Millisecond))

	// STEP 3: HTTP. Does the application answer correctly?
	client := &http.Client{Timeout: *timeout}
	t = time.Now()
	resp, err := client.Get(rawURL)
	if err != nil {
		fmt.Printf("[FAIL] HTTP request: %v\n", err)
		return errors.New("the server accepted the connection but the HTTP request failed (timeout or TLS problem)")
	}
	defer resp.Body.Close()
	fmt.Printf("[ OK ] HTTP response: %s (%v)\n", resp.Status, time.Since(t).Round(time.Millisecond))

	// If we were redirected, show where we ended up.
	if final := resp.Request.URL.String(); final != rawURL {
		fmt.Printf("[INFO] Redirected to: %s\n", final)
	}

	// If it is HTTPS, check how long the certificate is still valid.
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		expires := resp.TLS.PeerCertificates[0].NotAfter
		days := int(time.Until(expires).Hours() / 24)
		if days < 14 {
			fmt.Printf("[WARN] TLS certificate expires in %d days (%s)\n", days, expires.Format("2006-01-02"))
		} else {
			fmt.Printf("[ OK ] TLS certificate valid for %d more days\n", days)
		}
	}

	// Final verdict.
	fmt.Printf("\nDiagnosis: %s\n", hintForStatus(resp.StatusCode))

	// 4xx and 5xx return an error so scripts and CI see a non-zero exit code.
	if resp.StatusCode >= 400 {
		return fmt.Errorf("unhealthy: status %d", resp.StatusCode)
	}
	return nil
}

func init() {
	Register(healthCmd{})
}
