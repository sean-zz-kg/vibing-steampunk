package mcp

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
)

// Separate clients own cookies, locks, feature probes, caches and async tasks.
// Build DEV last: only DEV can use the legacy process-wide debugger terminal.
func ServeDestinations(devCfg, qasCfg *Config) error {
	devCfg.isolatedCache = true
	qasCfg.isolatedCache = true
	qasCfg.ReadOnly = true
	qasCfg.TransportReadOnly = true
	qasCfg.AllowTransportableEdits = false
	qas := NewServer(qasCfg)
	defer qas.adtClient.CloseTransport()
	dev := NewServer(devCfg)
	registerDestinations(dev, qas)
	return dev.ServeStdio()
}

func registerDestinations(dev, qas *Server) {
	tool := dev.mcpServer.ListTools()["SAP"].Tool
	mcp.WithString("destination", mcp.Enum("DEV", "QAS"), mcp.Description("Top-level SAP destination for this call only. Omit for DEV. QAS is read-only."))(&tool)
	tool.Description = "destination: DEV (default) or QAS (read-only). Specify on each call.\n" + tool.Description
	dev.mcpServer.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := req.GetArguments()
		for k := range args {
			switch k {
			case "action", "target", "params", "destination":
			default:
				return newToolResultError("Unexpected SAP argument. Use top-level destination DEV or QAS."), nil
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
		dst := "DEV"
		if v, ok := args["destination"]; ok {
			dst, _ = v.(string)
		}
		switch dst {
		case "DEV":
			return dev.handleUniversalTool(ctx, req)
		case "QAS":
			if !qasRead(args, params) {
				return newToolResultError("QAS is read-only: action denied before dispatch"), nil
			}
			if refusal := qas.identityRefusal(ctx, req); refusal != nil {
				return refusal, nil
			}
			return qas.handleUniversalTool(ctx, req)
		default:
			return newToolResultError("Unknown destination: expected DEV or QAS"), nil
		}
	})
}

// Deny by default, including RFC, execution and new actions. ADT's read-only
// controls remain active independently of this dispatch check.
func qasRead(args, params map[string]any) bool {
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
