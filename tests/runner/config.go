package runner

func DefaultSuites() []*SuiteGroup {
	unitFiles := []*TestFile{
		{Name: "core_types", Path: "unit/core_types_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/core/types", Tags: []string{"core", "types"}},
		{Name: "core_config", Path: "unit/core_config_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/core/config", Tags: []string{"core", "config"}},
		{Name: "core_errors", Path: "unit/core_errors_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/core/errors", Tags: []string{"core", "errors"}},
		{Name: "core_logging", Path: "unit/core_logging_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/core/logging", Tags: []string{"core", "logging"}},
		{Name: "pkg_ai_prompts", Path: "unit/pkg_ai_prompts_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/ai", Tags: []string{"pkg", "ai"}},
		{Name: "pkg_ai_request", Path: "unit/pkg_ai_request_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/ai", Tags: []string{"pkg", "ai"}},
		{Name: "pkg_crawler_url", Path: "unit/pkg_crawler_url_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/crawler", Tags: []string{"pkg", "crawler"}},
		{Name: "pkg_crawler_robots", Path: "unit/pkg_crawler_robots_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/crawler", Tags: []string{"pkg", "crawler"}},
		{Name: "pkg_crawler_backoff", Path: "unit/pkg_crawler_backoff_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/crawler", Tags: []string{"pkg", "crawler"}},
		{Name: "pkg_crawler_events", Path: "unit/pkg_crawler_event_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/crawler", Tags: []string{"pkg", "crawler"}},
		{Name: "pkg_extract", Path: "unit/pkg_extract_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/extract", Tags: []string{"pkg", "extract"}},
		{Name: "pkg_store", Path: "unit/pkg_store_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/store", Tags: []string{"pkg", "store"}},
		{Name: "pkg_registry", Path: "unit/pkg_registry_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/registry", Tags: []string{"pkg", "registry"}},
		{Name: "scopes_searcher", Path: "unit/scopes_searcher_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/scopes/doc.searcher", Tags: []string{"scopes", "searcher"}},
		{Name: "scopes_indexer", Path: "unit/scopes_indexer_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/scopes/doc.indexer", Tags: []string{"scopes", "indexer"}},
		{Name: "scopes_crawler", Path: "unit/scopes_crawler_crawl_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/scopes/doc.crawler", Tags: []string{"scopes", "crawler"}},
		{Name: "scopes_extractor", Path: "unit/scopes_extractor_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/scopes/doc.extractor", Tags: []string{"scopes", "extractor"}},
		{Name: "mergers", Path: "unit/mergers_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/mergers", Tags: []string{"mergers"}},
		{Name: "flows", Path: "unit/flows_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/flows", Tags: []string{"flows"}},
		{Name: "pkg_mcp", Path: "unit/pkg_mcp_tools_test.go", Type: SuiteUnit, Package: "github.com/neowspack/docxer/pkg/mcp", Tags: []string{"pkg", "mcp"}},
	}

	integrationFiles := []*TestFile{
		{Name: "store_persistence", Path: "integration/integration_store_test.go", Type: SuiteIntegration, Package: "github.com/neowspack/docxer/scopes/doc.storage", Tags: []string{"store"}, Timeout: "60s"},
		{Name: "searcher", Path: "integration/integration_searcher_test.go", Type: SuiteIntegration, Package: "github.com/neowspack/docxer/scopes/doc.searcher", Tags: []string{"searcher"}},
		{Name: "extractor", Path: "integration/integration_extract_test.go", Type: SuiteIntegration, Package: "github.com/neowspack/docxer/scopes/doc.extractor", Tags: []string{"extractor"}},
		{Name: "registry", Path: "integration/integration_registry_test.go", Type: SuiteIntegration, Package: "github.com/neowspack/docxer/pkg/registry", Tags: []string{"registry"}},
	}

	suites := []*SuiteGroup{
		{Type: SuiteUnit, Label: "Unit", Color: "green", Files: unitFiles},
		{Type: SuiteIntegration, Label: "Integration", Color: "cyan", Files: integrationFiles},
		{Type: SuiteSmoke, Label: "Smoke", Color: "yellow", Files: []*TestFile{}},
		{Type: SuiteReality, Label: "Reality", Color: "red", Files: []*TestFile{}},
	}

	for _, s := range suites {
		for _, f := range s.Files {
			f.Total = len(f.Tests)
		}
	}

	return suites
}
