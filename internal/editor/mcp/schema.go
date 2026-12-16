package mcp

func toolSchema(name string) map[string]any {
	fields := map[string]any{
		"workspaceId":  map[string]any{"type": "string", "description": "Authorized workspace ID; may be omitted only when a default exists."},
		"checkpointId": map[string]any{"type": "string", "description": "From custos_analyze."}, "planId": map[string]any{"type": "string", "description": "From custos_prepare_fixes."},
		"paths":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "maxItems": 100, "description": "Workspace-relative files or directories; defaults to the configured paths."},
		"path":   map[string]any{"type": "string", "description": "Workspace-relative path. custos_findings also accepts a directory."},
		"buffer": map[string]any{"type": "string", "description": "Supplied PHP source; never persisted and cannot authorize disk writes."},
		"query":  map[string]any{"type": "string", "description": "Case-insensitive; custos_rules matches every word."}, "rule": map[string]any{"type": "string", "description": "Rule ID, case-insensitive."}, "severity": map[string]any{"type": "string", "enum": []string{"error", "warning", "info"}},
		"cursor": map[string]any{"type": "string"}, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "default": 20},
		"offset":     map[string]any{"type": "integer", "minimum": 0, "description": "Zero-based byte offset, not a character offset. Ignored when line is given."},
		"line":       map[string]any{"type": "integer", "minimum": 1, "description": "One-based line, as reported by findings and symbols."},
		"column":     map[string]any{"type": "integer", "minimum": 1, "default": 1, "description": "One-based column in characters."},
		"kind":       map[string]any{"type": "string", "enum": []string{"class", "method", "function", "constant"}},
		"scope":      map[string]any{"type": "string", "enum": []string{"project", "vendor", "all"}, "description": "Defaults to all, or to project without a query."},
		"action":     map[string]any{"type": "string", "enum": []string{"list", "resume", "delete"}, "default": "list"},
		"iterative":  map[string]any{"type": "boolean", "default": false},
		"allowRisky": map[string]any{"type": "boolean", "default": false, "description": "With iterative, also apply risky quick-fixes (those listed in a finding's riskyFixes), like custos fix --allow-risky."},
		"complexity": map[string]any{"type": "boolean", "default": false, "description": "Check only the Complexity rules the configuration leaves enabled, and report each callable's modeled time and auxiliary space as a ComplexityEstimate finding, like custos analyse --complexity."},
		"mode":       map[string]any{"type": "string", "enum": []string{"check", "preview", "apply"}, "default": "check", "description": "check lists the changes; preview returns diffs; apply writes the files."},
		"choices":    map[string]any{"type": "array", "maxItems": 100, "items": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"findingId", "fix"}, "properties": map[string]any{"findingId": map[string]any{"type": "string"}, "fix": map[string]any{"type": "integer", "minimum": 0, "description": "Zero-based index in the finding's fix choices."}}}},
	}
	selections := map[string][]string{
		"workspace": {"workspaceId", "cursor", "limit"}, "analyze": {"workspaceId", "paths", "path", "buffer", "complexity"},
		"findings": {"workspaceId", "checkpointId", "rule", "severity", "path", "cursor", "limit"},
		"rules":    {"workspaceId", "query", "rule", "cursor", "limit"}, "symbols": {"workspaceId", "checkpointId", "query", "kind", "scope", "path", "cursor", "limit"},
		"type": {"workspaceId", "checkpointId", "path", "line", "column", "offset"}, "prepare_fixes": {"workspaceId", "checkpointId", "planId", "choices", "iterative", "allowRisky", "path", "rule", "cursor", "limit"},
		"apply_fixes": {"workspaceId", "planId"}, "checkpoints": {"workspaceId", "checkpointId", "action", "cursor", "limit"},
		"format": {"workspaceId", "paths", "mode", "cursor", "limit"},
	}
	required := map[string][]string{"findings": {"checkpointId"}, "symbols": {"checkpointId"}, "type": {"checkpointId", "path"}, "prepare_fixes": {"checkpointId"}, "apply_fixes": {"planId"}}
	props := map[string]any{}
	for _, field := range selections[name] {
		props[field] = fields[field]
	}
	schema := map[string]any{"type": "object", "additionalProperties": false, "properties": props}
	if fields := required[name]; len(fields) > 0 {
		schema["required"] = fields
	}
	return schema
}
