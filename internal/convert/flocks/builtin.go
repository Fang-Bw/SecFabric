package flocks

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	conv "github.com/JimWen/secfabric/internal/convert"
	"sigs.k8s.io/yaml"
)

// Built-ins have independent tool entry points; an action name is only unique
// within its tool. Never flatten files before resolving that scope.
type builtinTool struct {
	Name, Provider string
	Input          struct {
		Properties map[string]struct {
			Enum  []string
			Items struct{ Enum []string }
		}
	} `json:"inputSchema"`
	Handler struct {
		File     string `json:"script_file"`
		Function string
	}
}

type builtinAction struct {
	tool        builtinTool
	action, key string
}

func builtinPath(dir string) bool {
	path := "/" + filepath.ToSlash(filepath.Clean(dir)) + "/"
	return strings.Contains(path, "/builtin/device/") || strings.Contains(path, "/.flocks/plugins/tools/device/")
}

func builtinTools(dir string) ([]builtinTool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var result []builtinTool
	providers := map[string]bool{}
	for _, file := range files {
		tool, err := readBuiltinTool(file)
		if err != nil {
			return nil, err
		}
		if tool.Name != "" && tool.Handler.File != "" {
			result = append(result, tool)
			providers[tool.Provider] = true
		}
	}
	siblings, err := filepath.Glob(filepath.Join(filepath.Dir(dir), "*.yaml"))
	if err != nil {
		return nil, err
	}
	for _, file := range siblings {
		tool, err := readBuiltinTool(file)
		if err != nil {
			return nil, err
		}
		if !providers[tool.Provider] || tool.Provider == "" {
			continue
		}
		// A sibling may only delegate to an existing file in this plugin directory.
		if filepath.Base(tool.Handler.File) != tool.Handler.File {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, tool.Handler.File)); err == nil {
			result = append(result, tool)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}
func readBuiltinTool(file string) (builtinTool, error) {
	var tool builtinTool
	if strings.HasPrefix(filepath.Base(file), "_") {
		return tool, nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return tool, err
	}
	err = yaml.Unmarshal(b, &tool)
	return tool, err
}
func builtinInventory(tools []builtinTool) []builtinAction {
	var result []builtinAction
	counts := map[string]int{}
	for _, tool := range tools {
		actions := tool.Input.Properties["action"].Enum
		if len(actions) == 0 {
			actions = tool.Input.Properties["sections"].Items.Enum
		}
		if len(actions) == 0 {
			actions = []string{tool.Name}
		}
		for _, action := range actions {
			if action == "test" {
				continue
			}
			result = append(result, builtinAction{tool: tool, action: action, key: action})
			counts[action]++
		}
	}
	for i := range result {
		if counts[result[i].action] > 1 {
			result[i].key = result[i].tool.Name + "." + result[i].action
		}
	}
	return result
}
func builtinEntries(dir string, sources map[string]string, r *conv.Report) ([]endpoint, map[string]string, error) {
	tools, err := builtinTools(dir)
	if err != nil {
		return nil, nil, err
	}
	var entries []endpoint
	aliases := map[string]string{}
	tables := map[string]map[string]map[string]endpoint{}
	for _, item := range builtinInventory(tools) {
		// TDP reuses short labels across tool families (including labels that
		// collided with existing authored operations). Keep their full scope.
		if strings.HasPrefix(item.tool.Name, "tdp_") && item.tool.Name != "tdp_system_status" && len(item.tool.Input.Properties["action"].Enum) > 0 {
			item.key = item.tool.Name + "." + item.action
		}
		source, ok := sources[item.tool.Handler.File]
		if !ok {
			return nil, nil, fmt.Errorf("tool %s references missing local handler %s", item.tool.Name, item.tool.Handler.File)
		}
		e := builtinEndpointCached(filepath.Base(dir), source, sources, item, tables)
		e.Action = item.key
		e.Origin = item.tool.Name + "." + item.action
		entries = append(entries, e)
		aliases[item.tool.Name+":"+item.action] = item.key
		if item.key == item.action {
			aliases[item.action] = item.key
		}
	}
	r.Warnings = append(r.Warnings, "Built-in inventory includes tools without action enums and scopes repeated actions by tool. Extracted operations accept explicit wire query/body; source UI defaults, time windows, pagination loops and response projections are not inferred. Dynamic route/body workflows remain conversion gaps.")
	return entries, aliases, nil
}
