package api

// Common structured output schemas for different use cases

// PlannerResponseSchema defines the structure for planner responses
func PlannerResponseSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"type": {
				Type: "string",
				Enum: []interface{}{"conversation", "tool_execution"},
				Description: "Type of response - conversation for casual chat, tool_execution for tasks requiring tools",
			},
			"message": {
				Type: "string",
				Description: "Message for conversation type responses",
			},
			"tools": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"name": {
							Type: "string",
							Description: "Name of the tool to execute",
						},
						"parameters": {
							Type: "object",
							Description: "Parameters for the tool",
							AdditionalProperties: true,
						},
						"reasoning": {
							Type: "string",
							Description: "Brief explanation of why this tool is needed",
						},
					},
					Required: []string{"name", "parameters"},
				},
				Description: "List of tools to execute for tool_execution type",
			},
		},
		Required: []string{"type"},
	}
}

// DesktopAnalysisSchema defines structured output for desktop analysis
func DesktopAnalysisSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"active_application": {
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name": {
						Type: "string",
						Description: "Name of the active application",
					},
					"window_title": {
						Type: "string",
						Description: "Title of the active window",
					},
					"pid": {
						Type: "integer",
						Description: "Process ID of the application",
					},
				},
				Required: []string{"name", "window_title"},
			},
			"screen_info": {
				Type: "object",
				Properties: map[string]*JSONSchema{
					"resolution": {
						Type: "string",
						Description: "Screen resolution (e.g., '1920x1080')",
					},
					"mouse_position": {
						Type: "object",
						Properties: map[string]*JSONSchema{
							"x": {Type: "integer"},
							"y": {Type: "integer"},
						},
						Required: []string{"x", "y"},
					},
				},
				Required: []string{"resolution"},
			},
			"observations": {
				Type: "array",
				Items: &JSONSchema{
					Type: "string",
				},
				Description: "List of observations about what's visible on screen",
			},
			"suggested_actions": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"action": {
							Type: "string",
							Description: "Suggested action to take",
						},
						"tool": {
							Type: "string",
							Description: "Tool needed to perform the action",
						},
						"parameters": {
							Type: "object",
							AdditionalProperties: true,
							Description: "Parameters for the suggested tool",
						},
					},
					Required: []string{"action"},
				},
				Description: "Suggested actions based on the current screen state",
			},
		},
		Required: []string{"active_application", "screen_info", "observations"},
	}
}

// CodeAnalysisSchema defines structured output for code analysis
func CodeAnalysisSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"summary": {
				Type: "string",
				Description: "Brief summary of the code analysis",
			},
			"findings": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"type": {
							Type: "string",
							Enum: []interface{}{"function", "class", "variable", "import", "comment", "issue"},
							Description: "Type of finding",
						},
						"name": {
							Type: "string",
							Description: "Name of the code element",
						},
						"location": {
							Type: "object",
							Properties: map[string]*JSONSchema{
								"file": {Type: "string"},
								"line": {Type: "integer"},
								"column": {Type: "integer"},
							},
							Required: []string{"file", "line"},
						},
						"description": {
							Type: "string",
							Description: "Description of the finding",
						},
						"severity": {
							Type: "string",
							Enum: []interface{}{"info", "warning", "error", "critical"},
							Description: "Severity level for issues",
						},
					},
					Required: []string{"type", "name", "description"},
				},
			},
			"suggestions": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"suggestion": {
							Type: "string",
							Description: "Suggested improvement or action",
						},
						"priority": {
							Type: "string",
							Enum: []interface{}{"low", "medium", "high"},
							Description: "Priority of the suggestion",
						},
						"tool_needed": {
							Type: "string",
							Description: "Tool that could help implement this suggestion",
						},
					},
					Required: []string{"suggestion", "priority"},
				},
			},
		},
		Required: []string{"summary", "findings"},
	}
}

// TaskPlanningSchema defines structured output for task planning
func TaskPlanningSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"task_breakdown": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"step": {
							Type: "integer",
							Description: "Step number in the sequence",
						},
						"description": {
							Type: "string",
							Description: "Description of what this step accomplishes",
						},
						"tool": {
							Type: "string",
							Description: "Primary tool needed for this step",
						},
						"parameters": {
							Type: "object",
							AdditionalProperties: true,
							Description: "Parameters for the tool",
						},
						"expected_output": {
							Type: "string",
							Description: "Expected output or result from this step",
						},
						"dependencies": {
							Type: "array",
							Items: &JSONSchema{Type: "integer"},
							Description: "Step numbers this step depends on",
						},
					},
					Required: []string{"step", "description", "tool"},
				},
			},
			"estimated_time": {
				Type: "string",
				Description: "Estimated time to complete all steps",
			},
			"complexity": {
				Type: "string",
				Enum: []interface{}{"simple", "moderate", "complex", "very_complex"},
				Description: "Overall complexity assessment",
			},
			"risks": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"risk": {
							Type: "string",
							Description: "Description of the risk",
						},
						"mitigation": {
							Type: "string",
							Description: "How to mitigate this risk",
						},
					},
					Required: []string{"risk", "mitigation"},
				},
			},
		},
		Required: []string{"task_breakdown", "complexity"},
	}
}

// ErrorAnalysisSchema defines structured output for error analysis
func ErrorAnalysisSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"error_type": {
				Type: "string",
				Enum: []interface{}{"syntax", "runtime", "logical", "configuration", "dependency", "permission"},
				Description: "Category of the error",
			},
			"severity": {
				Type: "string",
				Enum: []interface{}{"low", "medium", "high", "critical"},
				Description: "Severity of the error",
			},
			"root_cause": {
				Type: "string",
				Description: "Identified root cause of the error",
			},
			"affected_components": {
				Type: "array",
				Items: &JSONSchema{Type: "string"},
				Description: "List of components affected by this error",
			},
			"solutions": {
				Type: "array",
				Items: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"solution": {
							Type: "string",
							Description: "Proposed solution",
						},
						"steps": {
							Type: "array",
							Items: &JSONSchema{Type: "string"},
							Description: "Steps to implement this solution",
						},
						"tools_needed": {
							Type: "array",
							Items: &JSONSchema{Type: "string"},
							Description: "Tools needed to implement this solution",
						},
						"confidence": {
							Type: "number",
							Description: "Confidence level (0-1) in this solution",
						},
					},
					Required: []string{"solution", "steps", "confidence"},
				},
			},
			"prevention": {
				Type: "string",
				Description: "How to prevent similar errors in the future",
			},
		},
		Required: []string{"error_type", "severity", "root_cause", "solutions"},
	}
}