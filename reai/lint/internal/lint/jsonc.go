package lint

import (
	"bytes"
	jsonv2 "encoding/json/v2"
)

// StripJSONC removes // line comments, /* block comments */, and trailing commas
// outside JSON string literals so standard encoding/json can parse wrangler.jsonc files.
func StripJSONC(input []byte) []byte {
	var noComments bytes.Buffer
	noComments.Grow(len(input))

	inString := false
	escaped := false
	for i := 0; i < len(input); i++ {
		c := input[i]
		if inString {
			noComments.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		if c == '"' {
			inString = true
			noComments.WriteByte(c)
			continue
		}

		if c == '/' && i+1 < len(input) {
			next := input[i+1]
			if next == '/' {
				i += 2
				for i < len(input) && input[i] != '\n' {
					i++
				}
				if i < len(input) {
					noComments.WriteByte('\n')
				}
				continue
			}
			if next == '*' {
				i += 2
				for i+1 < len(input) && !(input[i] == '*' && input[i+1] == '/') {
					if input[i] == '\n' {
						noComments.WriteByte('\n')
					}
					i++
				}
				i++
				continue
			}
		}

		noComments.WriteByte(c)
	}

	src := noComments.Bytes()
	var clean bytes.Buffer
	clean.Grow(len(src))

	inString = false
	escaped = false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			clean.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			clean.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n' || src[j] == '\r') {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				continue
			}
		}
		clean.WriteByte(c)
	}

	return clean.Bytes()
}

// UnmarshalJSONC parses JSONC content into v using Go's encoding/json/v2 engine.
func UnmarshalJSONC(input []byte, v any) error {
	return jsonv2.Unmarshal(StripJSONC(input), v)
}
