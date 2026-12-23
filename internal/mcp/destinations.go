package mcp

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// Separate clients own cookies, locks, feature probes, caches and async tasks.
func ServeDestinations(profiles map[string]*Config) error {
	if len(profiles) == 0 {
		return errors.New("no destinations configured")
	}
	servers := make(map[string]*Server, len(profiles))
	for name, cfg := range profiles {
		cfg.isolatedCache = true
		srv := NewServer(cfg)
		srv.adtClient.CaptureTerminalID()
		servers[name] = srv
	}
	host := registerDestinations(servers)
	for _, srv := range servers {
		if srv != host {
			defer srv.adtClient.CloseTransport()
			defer srv.closeDebugSession(context.Background())
		}
	}
	return host.ServeStdio()
}

// The host supplies stdio only. Every call selects its own server, even
// when the previous call used a different connection.
func registerDestinations(servers map[string]*Server) *Server {
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)
	defaultName := ""
	var list []map[string]any
	for _, name := range names {
		c := servers[name].config
		if c.DefaultDestination {
			defaultName = name
		}
		list = append(list, map[string]any{"name": name, "client": c.Client, "language": c.Language, "read_only": c.ReadOnly, "transport_read_only": c.TransportReadOnly, "default": c.DefaultDestination})
	}
	host := servers[names[0]]
	tool := host.mcpServer.ListTools()["SAP"].Tool
	hint := "Required for each SAP operation."
	if defaultName != "" {
		hint = "Omit to use " + defaultName + "."
	}
	mcp.WithString("destination", mcp.Enum(names...), mcp.Description("Top-level destination for this call. "+hint))(&tool)
	tool.Description = "Use action=destinations to list configured systems and permissions locally. " + hint + "\n" + tool.Description
	host.mcpServer.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := req.GetArguments()
		for k := range args {
			switch k {
			case "action", "target", "params", "destination":
			default:
				return newToolResultError("Unexpected SAP argument. Use a top-level destination."), nil
			}
		}
		params := getObject(args, "params")
		if _, ok := args["params"]; ok && params == nil {
			return newToolResultError("params must be an object"), nil
		}
		for k := range params {
			if strings.EqualFold(k, "destination") {
				return newToolResultError("destination must be top-level"), nil
			}
		}
		dst := defaultName
		if v, ok := args["destination"]; ok {
			dst, _ = v.(string)
			if servers[dst] == nil {
				return newToolResultError("Unknown destination. Use action=destinations."), nil
			}
		}
		if strings.EqualFold(firstParam(args, "action"), "destinations") {
			return newToolResultJSON(map[string]any{"destinations": list}), nil
		}
		srv := servers[dst]
		if srv == nil {
			return newToolResultError("No default configured. Specify destination."), nil
		}
		if srv.config.ReadOnly && !destinationRead(args, params) {
			return newToolResultError(dst + " is read-only: action denied before dispatch"), nil
		}
		if refusal := srv.identityRefusal(ctx, req); refusal != nil {
			return refusal, nil
		}
		return srv.handleUniversalTool(ctx, req)
	})
	return host
}

// Deny by default, including RFC, execution and new actions. ADT's read-only
// controls remain active independently of this dispatch check.
func destinationRead(args, params map[string]any) bool {
	switch strings.ToLower(firstParam(args, "action")) {
	case "", "info", "help", "read", "search", "grep", "revisions":
		return true
	case "query":
		_, params = queryTargetSQL("query", getStringParam(args, "target"), params)
		sql := firstParam(params, "sql_query", "sql", "query", "statement")
		if sql == "" {
			return true
		}
		fields := strings.Fields(sql)
		return len(fields) > 1 && strings.EqualFold(fields[0], "SELECT") && !strings.Contains(strings.TrimSuffix(sql, ";"), ";")
	case "analyze":
		switch getStringParam(params, "type") {
		case "definition", "references", "completion", "type_hierarchy", "class_components", "inactive_objects", "call_graph", "object_structure", "callers", "callees", "get_pretty_printer_settings":
			return true
		}
	case "system":
		switch getStringParam(params, "type") {
		case "", "system_info", "info", "components", "installed_components", "connection", "connection_info", "features", "list_transports", "get_transport", "get_user_transports", "get_transport_info":
			return true
		}
	case "i18n":
		switch firstParam(params, "op") {
		case "texts", "data_element_labels", "message_class_texts", "text_pool", "texts_get", "compare_languages":
			return true
		}
	}
	return false
}
