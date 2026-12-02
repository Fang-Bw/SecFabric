package capability

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Markdown renders the public capability contract reference, including nested
// schemas and optional fields. Property order is preserved by x-sf-order.
func Markdown(definitions []Definition) string {
	var document strings.Builder
	document.WriteString("# 能力字典 v1\n\n由 `GOTOOLCHAIN=local go run ./tools/capability` 从内置 YAML 生成，请勿手改。\n\n")
	for _, definition := range definitions {
		fmt.Fprintf(&document, "## %s · %s / %s\n\n类型：`%s`；风险：`%s`。\n\n", definition.ID, definition.Title["zh"], definition.Title["en"], definition.Kind, definition.Risk)
		writeSchemaReference(&document, "输入 / Input", definition.Input)
		writeSchemaReference(&document, "输出 / Output", definition.Output)
	}
	return document.String()
}

func writeSchemaReference(document *strings.Builder, title string, schema map[string]any) {
	// Built-in schemas are decoded from JSON, so marshaling cannot fail.
	data, _ := json.MarshalIndent(schema, "", "  ")
	fmt.Fprintf(document, "### %s\n\n```json\n%s\n```\n\n", title, data)
}
