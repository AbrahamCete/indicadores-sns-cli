package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasns"
	"github.com/AbrahamCete/indicadores-sns-cli/internal/jsonx"
	"github.com/AbrahamCete/indicadores-sns-cli/internal/safe"
)

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type toolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema map[string]any  `json:"inputSchema"`
	Annotations toolAnnotations `json:"annotations"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

func parseObjectNoDuplicateKeys(raw []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, errors.New("expected JSON object")
	}
	fields := make(map[string]json.RawMessage)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, errors.New("expected string key")
		}
		if _, exists := fields[key]; exists {
			return nil, errors.New("duplicate key")
		}
		if len(fields) >= maxMCPObjectKeys {
			return nil, errors.New("object key limit exceeded")
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, err
		}
		fields[key] = val
	}
	endTok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return nil, errors.New("unterminated JSON object")
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, errors.New("unexpected trailing tokens")
	}
	return fields, nil
}

func validateMetaObject(raw json.RawMessage) error {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("_meta must be a JSON object")
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return err
	}
	if v, ok := fields["progressToken"]; ok && !isValidProgressToken(v) {
		return errors.New("_meta.progressToken must be a string or integer")
	}
	return nil
}

func isValidProgressToken(raw json.RawMessage) bool {
	tv := trimJSONWhitespace(raw)
	if len(tv) == 0 {
		return false
	}
	if tv[0] == '"' {
		if jsonx.HasUnpairedSurrogateEscape(tv) {
			return false
		}
		var s string
		return json.Unmarshal(tv, &s) == nil
	}
	if (tv[0] >= '0' && tv[0] <= '9') || tv[0] == '-' {
		_, err := jsonx.ParseExactJSONInt64(tv)
		return err == nil
	}
	return false
}

func validateEmptyObjectParams(raw json.RawMessage) error {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("params must be a JSON object")
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return err
	}
	for k, v := range fields {
		if k != "_meta" {
			return errors.New("unexpected parameter")
		}
		if err := validateMetaObject(v); err != nil {
			return err
		}
	}
	return nil
}

func validateToolsListParams(raw json.RawMessage) error {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("params must be a JSON object")
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return err
	}
	for k, v := range fields {
		switch k {
		case "_meta":
			if err := validateMetaObject(v); err != nil {
				return err
			}
		case "cursor":
			s, err := decodeString(v, "cursor")
			if err != nil {
				return errors.New("cursor must be a string")
			}
			if s != "" {
				return errors.New("invalid cursor: tools/list does not support pagination")
			}
		default:
			return errors.New("unexpected parameter")
		}
	}
	return nil
}

func validateClientCapabilities(raw json.RawMessage) error {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("capabilities must be a JSON object")
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return err
	}
	if rawRoots, ok := fields["roots"]; ok {
		tr := trimJSONWhitespace(rawRoots)
		if len(tr) == 0 || tr[0] != '{' {
			return errors.New("capabilities.roots must be a JSON object")
		}
		rootsFields, err := parseObjectNoDuplicateKeys(tr)
		if err != nil {
			return fmt.Errorf("capabilities.roots: %w", err)
		}
		if rawLC, okLC := rootsFields["listChanged"]; okLC {
			tlc := trimJSONWhitespace(rawLC)
			if !bytes.Equal(tlc, []byte("true")) && !bytes.Equal(tlc, []byte("false")) {
				return errors.New("capabilities.roots.listChanged must be a boolean")
			}
		}
	}
	for _, key := range []string{"sampling", "elicitation", "experimental"} {
		if rawVal, ok := fields[key]; ok {
			tv := trimJSONWhitespace(rawVal)
			if len(tv) == 0 || tv[0] != '{' {
				return fmt.Errorf("capabilities.%s must be a JSON object", key)
			}
		}
	}
	return nil
}

func handleInitialize(id json.RawMessage, version string, rawParams json.RawMessage, hasParams bool) (rpcResponse, bool) {
	if !hasParams {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: params object is required"}}, false
	}
	trimmed := trimJSONWhitespace(rawParams)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: expected JSON object"}}, false
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: " + err.Error()}}, false
	}
	if rawMeta, ok := fields["_meta"]; ok {
		if err := validateMetaObject(rawMeta); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: " + err.Error()}}, false
		}
	}
	rawProto, okProto := fields["protocolVersion"]
	if !okProto {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: protocolVersion must be a non-empty string"}}, false
	}
	protoReq, err := decodeString(rawProto, "protocolVersion")
	if err != nil || strings.TrimSpace(protoReq) == "" {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: protocolVersion must be a non-empty string"}}, false
	}
	rawCaps, okCaps := fields["capabilities"]
	if !okCaps {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: capabilities must be a JSON object"}}, false
	}
	if err := validateClientCapabilities(rawCaps); err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: " + err.Error()}}, false
	}
	rawClient, okClient := fields["clientInfo"]
	trimmedClient := trimJSONWhitespace(rawClient)
	if !okClient || len(trimmedClient) == 0 || trimmedClient[0] != '{' {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo must be a JSON object"}}, false
	}
	clientFields, err := parseObjectNoDuplicateKeys(trimmedClient)
	if err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo: " + err.Error()}}, false
	}
	rn, okN := clientFields["name"]
	if !okN {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo.name must be a non-empty string"}}, false
	}
	clientName, err := decodeString(rn, "clientInfo.name")
	if err != nil || strings.TrimSpace(clientName) == "" {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo.name must be a non-empty string"}}, false
	}
	rv, okV := clientFields["version"]
	if !okV {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo.version must be a non-empty string"}}, false
	}
	clientVer, err := decodeString(rv, "clientInfo.version")
	if err != nil || strings.TrimSpace(clientVer) == "" {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid initialize params: clientInfo.version must be a non-empty string"}}, false
	}
	proto := defaultProtocolVersion
	if supportedProtocolVersions[protoReq] {
		proto = protoReq
	}
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]any{
			"protocolVersion": proto,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "indicadores-sns-cli", "version": version},
		},
	}, true
}

type props = map[string]any

func objectSchema(required []string, properties props) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties":           properties,
	}
}

func stringProp(pattern, description string) props {
	return props{"type": "string", "pattern": pattern, "description": description}
}

func enumProp(values []string, description string) props {
	return props{"type": "string", "enum": values, "description": description}
}

func textProp(description string, maxLength int) props {
	return props{"type": "string", "minLength": 1, "maxLength": maxLength, "description": description}
}

func yearProp(description string) props {
	return props{"type": "integer", "minimum": inclasns.MinYear, "maximum": inclasns.MaxYear, "description": description}
}

func indicatorProp() props {
	return stringProp(inclasns.IndicatorPattern, "Id of the indicator, such as 160, or its code with exactly four digits, such as 8200, as a string. Get it from sns_search_indicators. 10 and 0010 are different indicators.")
}

func listTools() []toolDefinition {
	ro := toolAnnotations{ReadOnlyHint: true, DestructiveHint: false, IdempotentHint: true, OpenWorldHint: true}
	const caveats = " Names are in Spanish. Figures are for Spain and its regions, never for hospitals. A null value means not available, not zero. Read the warnings array. Cite the source."
	const regions = "Regions separated by commas, as Spanish names or codes (Madrid, Cataluña, or MD,CT), or all. Default: Spain."
	return []toolDefinition{
		{
			Name:        "sns_waiting_lists",
			Description: "Waiting lists of the Spanish National Health System by region: mean wait in days, percentage of patients over the reference time, and patients per 1,000 inhabitants, for non-urgent surgery and for the first visit to a specialist." + caveats,
			InputSchema: objectSchema([]string{}, props{
				"ccaa": textProp(regions, inclasns.MaxRegionsText),
				"year": yearProp("Year of the figures. Default: the latest one."),
			}),
			Annotations: ro,
		},
		{
			Name:        "sns_search_indicators",
			Description: "Search the 186 key indicators of the Spanish National Health System (INCLASNS): life expectancy, mortality, diseases, lifestyle, safety, access, resources, and spending. Returns the ids that the other tools need." + caveats,
			InputSchema: objectSchema([]string{}, props{
				"query":  textProp("Words in Spanish. Each one must start a word of the name, description, domain, or group. Case and accents are ignored. Omit it to list everything.", inclasns.MaxQueryLength),
				"domain": textProp("Words of a heading, such as Mortalidad, Accesibilidad, gasto, or Sistema sanitario.", inclasns.MaxQueryLength),
				"limit":  props{"type": "integer", "minimum": 1, "maximum": inclasns.MaxLimit, "description": fmt.Sprintf("Rows per page (default %d).", inclasns.DefaultLimit)},
				"offset": props{"type": "integer", "minimum": 0, "maximum": inclasns.MaxOffset, "description": "Matching rows to skip (default 0). Pass next_offset from the previous page."},
			}),
			Annotations: ro,
		},
		{
			Name:        "sns_indicator_series",
			Description: "Yearly values of one health indicator for Spain or its regions." + caveats,
			InputSchema: objectSchema([]string{"indicator"}, props{
				"indicator": indicatorProp(),
				"ccaa":      textProp(regions, inclasns.MaxRegionsText),
				"from":      yearProp("First year. Default: the first one published."),
				"to":        yearProp("Last year. Default: the latest one published."),
				"sex":       enumProp([]string{inclasns.SexTotal, inclasns.SexMen, inclasns.SexWomen}, "Default: total, or women for the few indicators published for women only. Many indicators have no breakdown by sex; sex_breakdown tells which."),
			}),
			Annotations: ro,
		},
		{
			Name:        "sns_compare_regions",
			Description: "Compare one health indicator between two regions for one year, with Spain as a reference." + caveats,
			InputSchema: objectSchema([]string{"indicator", "ccaa1", "ccaa2"}, props{
				"indicator": indicatorProp(),
				"ccaa1":     textProp("First region, as a Spanish name or a code, such as Madrid or MD.", inclasns.MaxQueryLength),
				"ccaa2":     textProp("Second region.", inclasns.MaxQueryLength),
				"year":      yearProp("Year of the figures. Default: the latest one."),
			}),
			Annotations: ro,
		},
		{
			Name:        "sns_indicator_sheet",
			Description: "Technical sheet of one health indicator: definition, formula, observations, series breaks, periodicity, and data source. Returns a not_found tool error for an unknown indicator." + caveats,
			InputSchema: objectSchema([]string{"indicator"}, props{"indicator": indicatorProp()}),
			Annotations: ro,
		},
	}
}

func parseStrictArgs(raw json.RawMessage, allowed map[string]bool) (map[string]json.RawMessage, error) {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	if trimmed[0] != '{' {
		return nil, errors.New("arguments must be a JSON object")
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return nil, err
	}
	for k, v := range fields {
		if !allowed[k] {
			return nil, errors.New("unknown argument")
		}
		if bytes.Equal(trimJSONWhitespace(v), []byte("null")) {
			return nil, fmt.Errorf("argument %q must not be null", k)
		}
	}
	return fields, nil
}

func decodeString(raw json.RawMessage, name string) (string, error) {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", fmt.Errorf("argument %q must be a string", name)
	}
	if jsonx.HasUnpairedSurrogateEscape(trimmed) {
		return "", fmt.Errorf("argument %q contains an unpaired UTF-16 surrogate escape", name)
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return "", fmt.Errorf("argument %q must be a string", name)
	}
	return s, nil
}

func decodeIntegral(raw json.RawMessage, name string, minVal, maxVal int) (int, error) {
	trimmed := trimJSONWhitespace(raw)
	n, err := jsonx.ParseExactJSONInt64(trimmed)
	if err != nil {
		return 0, fmt.Errorf("argument %q must be an integer", name)
	}
	if n < int64(minVal) || n > int64(maxVal) {
		return 0, fmt.Errorf("argument %q must be an integer between %d and %d", name, minVal, maxVal)
	}
	return int(n), nil
}

func invalidParamsError(id json.RawMessage, msg string) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: boundErrorMessage("invalid arguments: " + msg)}}
}

type boundedRawBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *boundedRawBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.limit {
		return 0, errFrameTooLarge
	}
	return b.buf.Write(p)
}

// responseTooLarge is the short tool error that replaces an oversized result.
func responseTooLarge(id json.RawMessage, maxBytes int) rpcResponse {
	text := fmt.Sprintf(`{"error":{"code":"response_too_large","message":"response exceeded %d-byte output limit; retry with a smaller limit or a narrower filter"}}`, maxBytes)
	return rpcResponse{JSONRPC: "2.0", ID: id, Result: toolCallResult{Content: []toolContent{{Type: "text", Text: text}}, IsError: true}}
}

// toolJSONResponse encodes tool results as compact JSON inside content[0].text. The encoder
// holds the whole payload in memory before its first write, so the limit here only replaces
// oversized responses. The inclasns package bounds each upstream response beforehand.
func toolJSONResponse(id json.RawMessage, payload any, isError bool, maxBytes int) rpcResponse {
	if maxBytes <= 0 {
		maxBytes = maxResponseFrameBytes
	}
	bb := &boundedRawBuffer{limit: maxBytes}
	enc := json.NewEncoder(bb)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		if errors.Is(err, errFrameTooLarge) {
			return responseTooLarge(id, maxBytes)
		}
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32603, Message: "failed to encode tool response"}}
	}
	text := strings.TrimSuffix(bb.buf.String(), "\n")
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: toolCallResult{
			Content: []toolContent{{Type: "text", Text: text}},
			IsError: isError,
		},
	}
}

func mapDomainError(id json.RawMessage, err error, maxBytes int) rpcResponse {
	var valErr *inclasns.ValidationError
	if errors.As(err, &valErr) {
		return invalidParamsError(id, valErr.Message)
	}
	var nfErr *inclasns.NotFoundError
	if errors.As(err, &nfErr) {
		return toolJSONResponse(id, map[string]any{
			"error": map[string]any{
				"code":    "not_found",
				"message": safe.BoundRedacted(nfErr.Message, 512),
			},
		}, true, maxBytes)
	}
	var upErr *inclasns.UpstreamError
	if errors.As(err, &upErr) {
		code := "upstream_error"
		if upErr.Blocked {
			code = "rate_limited"
		}
		errObj := map[string]any{
			"code":    code,
			"message": safe.BoundRedacted(upErr.Message, 512),
		}
		if upErr.StatusCode > 0 {
			errObj["status_code"] = upErr.StatusCode
		}
		if upErr.RetryAfter != "" {
			errObj["retry_after"] = safe.BoundRedacted(upErr.RetryAfter, 64)
		}
		return toolJSONResponse(id, map[string]any{"error": errObj}, true, maxBytes)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return toolJSONResponse(id, map[string]any{
			"error": map[string]any{
				"code":    "timeout",
				"message": "request timed out",
			},
		}, true, maxBytes)
	}
	return toolJSONResponse(id, map[string]any{
		"error": map[string]any{
			"code":    "internal_error",
			"message": safe.BoundRedacted(err.Error(), 512),
		},
	}, true, maxBytes)
}

func handleToolCall(ctx context.Context, client *inclasns.Client, id json.RawMessage, rawParams json.RawMessage, maxBytes int) rpcResponse {
	trimmed := trimJSONWhitespace(rawParams)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: expected JSON object"}}
	}
	topFields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: " + err.Error()}}
	}
	var (
		name    string
		rawArgs json.RawMessage
		hasName bool
		hasArgs bool
	)
	for k, v := range topFields {
		switch k {
		case "name":
			s, err := decodeString(v, "name")
			if err != nil || strings.TrimSpace(s) == "" || !utf8.ValidString(s) {
				return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: name must be a non-empty string"}}
			}
			name, hasName = s, true
		case "arguments":
			rawArgs, hasArgs = v, true
		case "_meta":
			if err := validateMetaObject(v); err != nil {
				return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: " + err.Error()}}
			}
		default:
			return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: unexpected parameter"}}
		}
	}
	if !hasName {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: name is required"}}
	}
	if !hasArgs {
		rawArgs = json.RawMessage(`{}`)
	}
	if trimmedArgs := trimJSONWhitespace(rawArgs); len(trimmedArgs) == 0 || trimmedArgs[0] != '{' {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: arguments must be a JSON object"}}
	}
	call, ok := toolHandlers[name]
	if !ok {
		return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid tools/call params: unknown tool"}}
	}
	res, err := call(ctx, client, rawArgs)
	if err != nil {
		return mapDomainError(id, err, maxBytes)
	}
	return toolJSONResponse(id, res, false, maxBytes)
}

// toolHandlers decode their arguments strictly and then query the client, which validates
// values before any network I/O.
var toolHandlers = map[string]func(context.Context, *inclasns.Client, json.RawMessage) (any, error){
	"sns_waiting_lists": func(ctx context.Context, c *inclasns.Client, raw json.RawMessage) (any, error) {
		var q inclasns.WaitingListsQuery
		if err := decodeArgs(raw, arguments{"ccaa": &q.Regions, "year": &q.Year}); err != nil {
			return nil, err
		}
		return c.WaitingLists(ctx, q)
	},
	"sns_search_indicators": func(ctx context.Context, c *inclasns.Client, raw json.RawMessage) (any, error) {
		q := inclasns.IndicatorsQuery{Limit: inclasns.DefaultLimit}
		if err := decodeArgs(raw, arguments{"query": &q.Search, "domain": &q.Domain, "limit": &q.Limit, "offset": &q.Offset}); err != nil {
			return nil, err
		}
		return c.Indicators(ctx, q)
	},
	"sns_indicator_series": func(ctx context.Context, c *inclasns.Client, raw json.RawMessage) (any, error) {
		var q inclasns.SeriesQuery
		if err := decodeArgs(raw, arguments{"indicator": &q.Indicator, "ccaa": &q.Regions, "from": &q.From, "to": &q.To, "sex": &q.Sex}); err != nil {
			return nil, err
		}
		return c.Series(ctx, q)
	},
	"sns_compare_regions": func(ctx context.Context, c *inclasns.Client, raw json.RawMessage) (any, error) {
		var q inclasns.CompareQuery
		if err := decodeArgs(raw, arguments{"indicator": &q.Indicator, "ccaa1": &q.First, "ccaa2": &q.Second, "year": &q.Year}); err != nil {
			return nil, err
		}
		return c.Compare(ctx, q)
	},
	"sns_indicator_sheet": func(ctx context.Context, c *inclasns.Client, raw json.RawMessage) (any, error) {
		var indicator string
		if err := decodeArgs(raw, arguments{"indicator": &indicator}); err != nil {
			return nil, err
		}
		return c.Sheet(ctx, indicator)
	},
}

// arguments maps argument names to *string or *int destinations.
type arguments map[string]any

// decodeArgs fills the destinations. It rejects unknown, null, empty, and wrongly typed
// values. Absent arguments keep the value of their destination.
func decodeArgs(raw json.RawMessage, dst arguments) error {
	allowed := map[string]bool{}
	for name := range dst {
		allowed[name] = true
	}
	args, err := parseStrictArgs(raw, allowed)
	if err != nil {
		return &inclasns.ValidationError{Message: err.Error()}
	}
	for name, v := range args {
		switch p := dst[name].(type) {
		case *string:
			*p, err = decodeString(v, name)
			if err == nil && (safe.HasInvalidInput(*p) || safe.IsEffectivelyEmpty(*p)) {
				err = fmt.Errorf("argument %q must be visible text without control or BiDi characters", name)
			}
		case *int:
			lo, hi := integerRange(name)
			*p, err = decodeIntegral(v, name, lo, hi)
		}
		if err != nil {
			return &inclasns.ValidationError{Message: err.Error()}
		}
	}
	return nil
}

func integerRange(name string) (lo, hi int) {
	switch name {
	case "limit":
		return 1, inclasns.MaxLimit
	case "offset":
		return 0, inclasns.MaxOffset
	}
	return inclasns.MinYear, inclasns.MaxYear // year, from, and to
}

func parseCancelledNotificationParams(raw json.RawMessage) (string, bool) {
	trimmed := trimJSONWhitespace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return "", false
	}
	fields, err := parseObjectNoDuplicateKeys(trimmed)
	if err != nil {
		return "", false
	}
	var reqIDRaw json.RawMessage
	var hasReqID bool
	for k, v := range fields {
		switch k {
		case "requestId":
			reqIDRaw = v
			hasReqID = true
		case "reason":
			if _, err := decodeString(v, "reason"); err != nil {
				return "", false
			}
		case "_meta":
			if err := validateMetaObject(v); err != nil {
				return "", false
			}
		default:
			return "", false
		}
	}
	if !hasReqID {
		return "", false
	}
	return canonicalRequestID(reqIDRaw)
}
