package types

import (
	coretypes "github.com/neowspack/docxer/core/types"
)

type SiteConfig = coretypes.SiteConfig
type Page = coretypes.Page
type Heading = coretypes.Heading
type Chunk = coretypes.Chunk
type SiteIndex = coretypes.SiteIndex
type PageMeta = coretypes.PageMeta
type TFIDFIndex = coretypes.TFIDFIndex
type SearchQuery = coretypes.SearchQuery
type SearchResult = coretypes.SearchResult
type SearchResponse = coretypes.SearchResponse
type EmbeddingRequest = coretypes.EmbeddingRequest
type EmbeddingResponse = coretypes.EmbeddingResponse
type EmbeddingData = coretypes.EmbeddingData
type ChatMessage = coretypes.ChatMessage
type ChatRequest = coretypes.ChatRequest
type ChatResponse = coretypes.ChatResponse
type ChatChoice = coretypes.ChatChoice
type SiteConfigFile = coretypes.SiteConfigFile
type Config = coretypes.Config
type AIConfig = coretypes.AIConfig
type ServeConfig = coretypes.ServeConfig
type Stats = coretypes.Stats
type MCPRequest = coretypes.MCPRequest
type MCPResponse = coretypes.MCPResponse
type MCPError = coretypes.MCPError
type MCPTool = coretypes.MCPTool
type MCPInputSchema = coretypes.MCPInputSchema
type MCPProperty = coretypes.MCPProperty
type MCPToolAnnotation = coretypes.MCPToolAnnotation
type MCPContentItem = coretypes.MCPContentItem
type MCPPrompt = coretypes.MCPPrompt
type MCPPromptArgument = coretypes.MCPPromptArgument
type PageSummary = coretypes.PageSummary
type PaginationResponse = coretypes.PaginationResponse

const (
	SearchModeResults     = coretypes.SearchModeResults
	SearchModeSummary     = coretypes.SearchModeSummary
	SearchModeAnswer      = coretypes.SearchModeAnswer
	SearchModeConnections = coretypes.SearchModeConnections
	SearchModeUnderstand  = coretypes.SearchModeUnderstand

	SuggestModeTerms       = coretypes.SuggestModeTerms
	SuggestModeRelated     = coretypes.SuggestModeRelated
	SuggestModeConnections = coretypes.SuggestModeConnections

	ResponseFormatMarkdown = coretypes.ResponseFormatMarkdown
	ResponseFormatJSON     = coretypes.ResponseFormatJSON

	CharacterLimit = coretypes.CharacterLimit
)
