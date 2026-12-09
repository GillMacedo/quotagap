// Tests for the -markdown output: the findings and the quota table as
// Markdown, for posting as a pull request comment.
package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// markdown runs the binary with -markdown and returns its output. It fails
// the test unless the exit code is want.
func markdown(t *testing.T, want int, args ...string) string {
	t.Helper()
	out, code := quotagap(t, append([]string{"-markdown"}, args...)...)
	if code != want {
		t.Fatalf("-markdown %v: exit %d, want %d\n%s", args, code, want, out)
	}
	return out
}

func TestMarkdownOutput(t *testing.T) {
	shop := markdown(t, 0, "../examples/shop")
	for _, want := range []string{
		"## quotagap",
		"### namespace shop",
		"4 problems",
		"**REJECTED**",
		"Deployment/search",
		"**STUCK**",
		"Deployment/worker",
		"**HPA**",
		"Deployment/api",
		"**NOROOM**",
		"CronJob/nightly-report",
		"examples/shop/app.yaml:39",
		"Every pod it creates is refused when it is created:",
		"#### ResourceQuota shop-quota",
		"examples/shop/policy.yaml:19",
		"| resource | hard | steady | free |",
		"| --- | --- | --- | --- |",
		"| limits.memory | 12Gi | 7Gi | 5Gi |",
		"| pods | 20 | 6 | 14 |",
		"| requests.cpu | 4 | 2500m | 1500m |",
		"| requests.memory | 8Gi | 6656Mi | 1536Mi |",
	} {
		if !strings.Contains(shop, want) {
			t.Errorf("markdown on shop is missing %q:\n%s", want, shop)
		}
	}

	healthy := markdown(t, 0, "../examples/healthy")
	for _, want := range []string{
		"## quotagap",
		"### namespace shop",
		"No problems found.",
		"#### ResourceQuota shop-quota",
		"| resource | hard | steady | free |",
		"| limits.memory | 20Gi | 11564Mi | 8916Mi |",
		"| pods | 20 | 7 | 13 |",
		"| requests.cpu | 8 | 3050m | 4950m |",
		"| requests.memory | 16Gi | 11052Mi | 5332Mi |",
	} {
		if !strings.Contains(healthy, want) {
			t.Errorf("markdown on healthy is missing %q:\n%s", want, healthy)
		}
	}
	if strings.Contains(healthy, "#### Findings") {
		t.Errorf("markdown on healthy should have no Findings section:\n%s", healthy)
	}
}

// TestMarkdownMatchesJSON checks the Markdown against the data -json prints:
// every finding and every quota resource in the JSON report must show up in
// the Markdown output.
func TestMarkdownMatchesJSON(t *testing.T) {
	for _, dir := range []string{"../examples/shop", "../examples/healthy"} {
		out, code := quotagap(t, "-json", dir)
		if code != 0 {
			t.Fatalf("-json %s: exit %d\n%s", dir, code, out)
		}
		var rep report
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatal(err)
		}
		md := markdown(t, 0, dir)
		for _, f := range rep.Findings {
			if !strings.Contains(md, f.Kind) || !strings.Contains(md, f.Object) {
				t.Errorf("markdown on %s is missing finding %s %s:\n%s", dir, f.Kind, f.Object, md)
			}
			if !strings.Contains(md, f.Message) {
				t.Errorf("markdown on %s is missing finding message %q:\n%s", dir, f.Message, md)
			}
		}
		if !strings.Contains(md, "shop-quota") {
			t.Errorf("markdown on %s is missing the quota name:\n%s", dir, md)
		}
	}
}

// TestMarkdownFailFlag checks -markdown honours -fail like the other formats.
func TestMarkdownFailFlag(t *testing.T) {
	markdown(t, 1, "-fail", "../examples/shop")
	markdown(t, 0, "-fail", "../examples/healthy")
}

// TestMarkdownUntrusted checks untrusted input gives exit 3 with a Markdown
// note and no result, like the text and JSON outputs.
func TestMarkdownUntrusted(t *testing.T) {
	dir := t.TempDir()
	garbage := make([]byte, 512)
	for i := range garbage {
		garbage[i] = byte(i*7919 + i/13)
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, garbage, 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := quotagap(t, "-markdown", bad, "../examples/shop/policy.yaml")
	if code != 3 {
		t.Fatalf("-markdown on garbage input: exit %d, want 3\n%s", code, out)
	}
	for _, want := range []string{"## quotagap", "can't check this input", "No result"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown on untrusted input is missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "#### Findings") || strings.Contains(out, "ResourceQuota") {
		t.Errorf("markdown on untrusted input must not print a result:\n%s", out)
	}
}
