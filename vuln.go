package vuln

import (
	"golang.org/x/text/language"
)

// ParseResult represents the result of parsing a language tag string
type ParseResult struct {
	Input     string
	Tag       language.Tag
	Error     error
	IsUndefined bool
}

// Parse parses language tags from the provided string array and returns results
func Parse(args []string) []ParseResult {
	results := make([]ParseResult, 0, len(args))
	for _, arg := range args {
		tag, err := language.Parse(arg)
		result := ParseResult{
			Input: arg,
			Tag:   tag,
			Error: err,
		}
		if err == nil && tag == language.Und {
			result.IsUndefined = true
		}
		results = append(results, result)
	}
	return results
}
