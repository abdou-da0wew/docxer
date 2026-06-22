// Package mergers coordinates cross-scope operations.
//
// A merger connects two or more scopes without containing business logic
// itself. The mergers in this package orchestrate the full document pipeline:
//
//   - CrawlDiscover: coordinates doc.crawler + doc.storage to crawl a site
//   - IndexSite:     coordinates docextractor + docindexer + doc.storage to index pages
//   - SearchSite:    coordinates doc.storage + docsearcher to search indexed sites
package mergers
