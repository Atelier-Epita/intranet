//go:build validation

package invoice_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Validator versions (override the images with VERAPDF_IMAGE / JAVA_IMAGE, the jar with
// MUSTANG_JAR).
const (
	veraPDFImage = "verapdf/cli:v1.30.3"
	javaImage    = "eclipse-temurin:21-jre"
	mustangVer   = "2.26.0"
	mustangURL   = "https://github.com/ZUGFeRD/mustangproject/releases/download/core-" + mustangVer + "/Mustang-CLI-" + mustangVer + ".jar"
	mustangSHA   = "42d7868cb68264874a7b8cab4c3587b03b23ccc7cd72373da917f66758bb9736"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// mustangJar returns the path of the Mustang CLI jar, downloading (and checking) it into the
// user cache on first use.
func mustangJar(t *testing.T) string {
	t.Helper()
	if p := os.Getenv("MUSTANG_JAR"); p != "" {
		return p
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cache, "atelier-validators")
	path := filepath.Join(dir, "Mustang-CLI-"+mustangVer+".jar")
	if b, err := os.ReadFile(path); err == nil && digest(b) == mustangSHA {
		return path
	}
	t.Logf("downloading %s", mustangURL)
	resp, err := http.Get(mustangURL) //nolint:noctx // test helper
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || digest(b) != mustangSHA {
		t.Fatalf("mustang download: status %d, err %v", resp.StatusCode, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil { //nolint:gosec // public tool
		t.Fatal(err)
	}
	return path
}

func digest(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// docker runs a throw-away container without network and returns its standard output.
func docker(t *testing.T, mounts map[string]string, args ...string) string {
	t.Helper()
	cmd := []string{"run", "--rm", "--network", "none"}
	for host, ctr := range mounts {
		cmd = append(cmd, "-v", host+":"+ctr+":ro")
	}
	var out, errb bytes.Buffer
	c := exec.Command("docker", append(cmd, args...)...) //nolint:gosec // test harness
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		t.Logf("docker %v: %v\n%s", args, err, errb.String())
	}
	return out.String()
}

// result is the outcome of one validator on one file.
type result struct {
	OK       bool
	Errors   []string
	Warnings []string
}

func (r result) String() string {
	s := "FAIL"
	if r.OK {
		s = "PASS"
	}
	return fmt.Sprintf("%s (%d errors, %d warnings)", s, len(r.Errors), len(r.Warnings))
}

var veraRuleRe = regexp.MustCompile(`(?m)^\s+FAIL (\S+)`)

// veraPDF validates dir/name against PDF/A-3B.
func veraPDF(t *testing.T, dir, name string) result {
	out := docker(t, map[string]string{dir: "/data"}, env("VERAPDF_IMAGE", veraPDFImage),
		"--flavour", "3b", "--format", "text", "-v", "/data/"+name)
	r := result{OK: strings.HasPrefix(strings.TrimSpace(out), "PASS ")}
	for _, m := range veraRuleRe.FindAllStringSubmatch(out, -1) {
		r.Errors = append(r.Errors, "veraPDF rule "+m[1])
	}
	if !r.OK && len(r.Errors) == 0 {
		r.Errors = append(r.Errors, strings.TrimSpace(out))
	}
	return r
}

var (
	sectionRe = regexp.MustCompile(`(?s)<(pdf|xml)>(.*?)</(?:pdf|xml)>`)
	summaryRe = regexp.MustCompile(`<summary status="(\w+)"/>`)
	messageRe = regexp.MustCompile(`(?s)<(error|warning)[^>]*>(.*?)</(?:error|warning)>`)
	assertRe  = regexp.MustCompile(`clause=([\d.]+), testNumber=(\d+)\], status=failed`)
)

// mustang validates dir/name as Factur-X: PDF/A (embedded veraPDF) and the XML against the
// XSD and the EN 16931 (and French) Schematron rules.
func mustang(t *testing.T, dir, name string) result {
	jar := mustangJar(t)
	out := docker(t, map[string]string{dir: "/data", filepath.Dir(jar): "/tools"}, "-w", "/tmp", env("JAVA_IMAGE", javaImage),
		"java", "-Xmx1g", "-jar", "/tools/"+filepath.Base(jar), "--no-notices", "--action", "validate", "--source", "/data/"+name)
	i := strings.Index(out, "<validation")
	if i < 0 {
		return result{Errors: []string{"no Mustang report: " + out}}
	}
	report := out[i:]
	r := result{OK: true}
	sections := sectionRe.FindAllStringSubmatch(report, -1)
	if len(sections) != 2 {
		r.OK, r.Errors = false, append(r.Errors, "missing pdf or xml section")
	}
	for _, s := range sections {
		if m := summaryRe.FindStringSubmatch(s[2]); m == nil || m[1] != "valid" {
			r.OK = false
			r.Errors = append(r.Errors, s[1]+" invalid")
		}
		for _, a := range assertRe.FindAllStringSubmatch(s[2], -1) {
			r.Errors = append(r.Errors, "PDF/A rule "+a[1]+"-"+a[2])
		}
		for _, m := range messageRe.FindAllStringSubmatch(s[2], -1) {
			msg := strings.Join(strings.Fields(m[2]), " ")
			if m[1] == "error" {
				r.Errors = append(r.Errors, msg)
			} else {
				r.Warnings = append(r.Warnings, msg)
			}
		}
	}
	if m := summaryRe.FindAllStringSubmatch(report, -1); len(m) == 0 || m[len(m)-1][1] != "valid" {
		r.OK = false
	}
	return r
}
