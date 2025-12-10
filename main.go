package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type unixDialer string

func (ud unixDialer) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	d := net.Dialer{}
	return d.DialContext(ctx, "unix", string(ud))
}

func run() error {
	sock := flag.String("sock", "", "unix socket path")
	base := flag.String("url", "https://pkimet.al", "server base URL")
	method := flag.String("method", "lintcert", "pkimetal method")
	format := flag.String("format", "json", "output format. json, text, html")
	profile := flag.String("profile", "", "Profile to lint with. Default autodetects")
	severity := flag.String("severity", "meta", "Minimum severity level to return")

	flag.Parse()
	if flag.NArg() != 1 {
		return fmt.Errorf("usage: %s [options, see -h] cert.pem", os.Args[0])
	}
	pem, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 60 * time.Second}
	if *sock != "" {
		client.Transport = &http.Transport{DialContext: unixDialer(*sock).dial}
	}

	form := url.Values{
		"b64input": {string(pem)},
		"format":   {*format},
		"severity": {*severity},
	}
	if *profile != "" {
		form.Set("profile", *profile)
	}

	endpoint := strings.TrimRight(*base, "/") + "/" + *method
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %s: %s", resp.Status, body)
	}
	os.Stdout.Write(body)

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
