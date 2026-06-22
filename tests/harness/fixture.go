package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func WriteFixture(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create fixture dir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	return path
}

func ReadFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	return string(data)
}

func SampleHTML() string {
	return `<!DOCTYPE html>
<html><head><title>Test Page</title></head>
<body>
<h1>Main Heading</h1>
<p>This is a test paragraph with some content.</p>
<h2>Section One</h2>
<p>Content for section one.</p>
<h3>Subsection</h3>
<p>Deeper content.</p>
<pre><code>code block here</code></pre>
</body></html>`
}

func SampleConfigJSON(dataDir string) string {
	return `{
  "data_dir": "` + dataDir + `",
  "cache_size": 5,
  "ai": {
    "base_url": "https://api.example.com",
    "model": "test-model",
    "api_key": "test-key"
  },
  "serve": {
    "host": "127.0.0.1",
    "port": 9999
  }
}`
}
