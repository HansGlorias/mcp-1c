package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/feenlace/mcp-1c/onec"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// executeInput is the input for the execute_code tool.
type executeInput struct {
	Code string `json:"code"`
}

// ExecuteCodeTool returns the MCP tool definition for execute_code.
func ExecuteCodeTool() *mcp.Tool {
	destructive := true
	return &mcp.Tool{
		Name:        "execute_code",
		Title:       "Выполнить код на встроенном языке",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive},
		Description: "Выполнить произвольный код на встроенном языке 1С (BSL) в серверном контексте базы. " +
			"Используй для наполнения, очистки и проверки данных: создать и провести документы, " +
			"изменить записи регистров, прогнать служебную обработку. " +
			"Код выполняется через Выполнить(). Чтобы вернуть данные — выведи их через Сообщить(...), " +
			"весь вывод Сообщить попадёт в ответ; само значение код не возвращает. " +
			"Контекст серверный: форм и интерактива нет. " +
			"ВНИМАНИЕ: это полное исполнение кода в базе, применяй осознанно.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"code": {
					"type": "string",
					"description": "Код на встроенном языке 1С. Для вывода результата используй Сообщить(...)."
				}
			},
			"required": ["code"]
		}`),
	}
}

// NewExecuteCodeHandler returns a ToolHandler that executes BSL code in 1C (server context).
func NewExecuteCodeHandler(client *onec.Client) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input executeInput
		if err := json.Unmarshal(req.Params.Arguments, &input); err != nil {
			return nil, fmt.Errorf("parsing input: %w", err)
		}
		if strings.TrimSpace(input.Code) == "" {
			return nil, fmt.Errorf("code is required")
		}

		body := onec.ExecuteRequest{Code: input.Code}
		var result onec.ExecuteResult
		if err := client.Post(ctx, "/execute", body, &result); err != nil {
			return nil, fmt.Errorf("executing code in 1C: %w", err)
		}

		return textResult(formatExecuteResult(&result)), nil
	}
}

// formatExecuteResult renders the execution outcome as markdown.
func formatExecuteResult(r *onec.ExecuteResult) string {
	var b strings.Builder

	if r.Success {
		b.WriteString("## Код выполнен\n\n")
	} else {
		b.WriteString("## Ошибка выполнения\n\n")
		if r.Error != "" {
			fmt.Fprintf(&b, "```\n%s\n```\n\n", r.Error)
		}
	}

	if len(r.Output) > 0 {
		b.WriteString("### Сообщения\n\n")
		for _, line := range r.Output {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	} else if r.Success {
		b.WriteString("Нет вывода (Сообщить не вызывался).\n")
	}

	return b.String()
}
