package repomcp

import (
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
)

// Lookup maps lookup.Lookup to its MCP tool shape.
type Lookup struct{}

// ToMCP maps a lookup.Lookup to its MCP tool shape.
func (Lookup) ToMCP(l lookup.Lookup) schema.GetLookupOutput {
	return schema.GetLookupOutput{
		Category: string(l.Category),
		Values:   l.Values,
	}
}
