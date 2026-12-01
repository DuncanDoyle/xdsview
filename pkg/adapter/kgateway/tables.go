package kgateway

import (
	"path"
	"slices"
	"strings"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
)

// PolicyTableVersion is the kgateway version the policy field table was
// checked against (R14). Each entry cites its source; re-read them at every bump.
const PolicyTableVersion = "v2.5.2"

// policyFilterKinds maps a TrafficPolicy merge field to the Envoy filter kind
// it configures (pkg/kgateway/extensions2/plugins/trafficpolicy). Merge names
// can differ from spec names: oauth2 records as "oidc".
var policyFilterKinds = map[string]string{
	"extAuth":          "ext_authz",       // extauth_policy.go:203
	"extProc":          "ext_proc",        // extproc_policy.go:211
	"rateLimit.global": "ratelimit",       // global_rate_limit_plugin.go:205
	"rateLimit.local":  "local_ratelimit", // local_rate_limit_plugin.go:143
	"cors":             "cors",            // cors_policy.go:56
	"headerModifiers":  "header_mutation", // header_modifiers.go:93, traffic_policy_plugin.go:668
	"compression":      "compressor",      // compression.go:163, one filter per codec
	"decompression":    "decompressor",    // compression.go:258
	"oidc":             "oauth2",          // oauth2.go:553
	"csrf":             "csrf",            // csrf_policy.go:53
	"buffer":           "buffer",          // buffer.go:123
	"rbac":             "rbac",            // rbac.go:64
	"apiKeyAuth":       "api_key_auth",    // api_key_auth.go:304
	"basicAuth":        "basic_auth",      // basic_auth_policy.go:78
	"faultInjection":   "fault",           // fault_injection.go:104
}

// globalDisable maps a field to the helper filter kgateway enables per route
// when a policy turns that feature off (extauth_policy.go:189,
// extproc_policy.go:204, jwt.go:96). kgateway installs it as a set_metadata
// filter with one entry writing {"disable": true} to "dev.kgateway.disable_<name>"
// (utils.go:34-65).
var globalDisable = map[string]string{
	"extAuth": "ext_auth",
	"extProc": "ext_proc",
	"jwt":     "jwt",
}

const setMetadataType = "type.googleapis.com/envoy.extensions.filters.http.set_metadata.v3.Config"

// isDisableHelper reports whether f is kgateway's global_disable/<name> helper.
func isDisableHelper(f model.HTTPFilter, name string) bool {
	if f.Name != "global_disable/"+name || f.Type != setMetadataType {
		return false
	}
	// kgateway writes exactly one entry; anything else is not its helper.
	md, _ := f.TypedConfig["metadata"].([]any)
	if len(md) != 1 {
		return false
	}
	entry, _ := md[0].(map[string]any)
	value, _ := entry["value"].(map[string]any)
	return entry["metadata_namespace"] == "dev.kgateway.disable_"+name && value["disable"] == true
}

// jwtField configures a jwt_authn filter, checked by the slot's name too:
// "jwt" or "jwt/<provider>" (jwt.go:106, 574-578). oauth2's own JWT slot,
// "envoy.filters.http.oauth2/jwt/...", is not this field's.
const jwtField = "jwt"

// transformationField configures the rustformation filter instance
// (traffic_policy_plugin.go:45, 533).
const transformationField = "transformation"

// PolicyFields lists every TrafficPolicy field the table links to a filter.
func PolicyFields() []string {
	out := []string{transformationField, jwtField, httpACLField}
	for f := range policyFilterKinds {
		out = append(out, f)
	}
	slices.Sort(out)
	return out
}

// rustformationFilter is OSS kgateway's transformation filter instance
// (traffic_policy_plugin.go:45). Its module also backs the ext_auth_enabled
// helper, so the instance name is checked as well as the module.
const rustformationFilter = "dynamic_modules/simple_mutations"

const (
	dynamicModuleType = "type.googleapis.com/envoy.extensions.filters.http.dynamic_modules.v3.DynamicModuleFilter"
	executeActionType = "type.googleapis.com/envoy.extensions.filters.http.composite.v3.ExecuteFilterAction"
)

// candidate is a filter a slot may run: the slot's own, or a Composite delegate.
type candidate struct {
	name, typ string
	config    map[string]any
}

// candidates returns f itself, then every delegate its Composite config names
// in an ExecuteFilterAction (Phase 8 #5). f.Type is already the sole delegate's
// type when all delegates share one.
func candidates(f model.HTTPFilter) []candidate {
	out := []candidate{{f.Name, f.Type, f.TypedConfig}}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if v["@type"] == executeActionType {
				ext, _ := v["typed_config"].(map[string]any)
				tc, _ := ext["typed_config"].(map[string]any)
				name, _ := ext["name"].(string)
				typ, _ := tc["@type"].(string)
				if typ != "" {
					out = append(out, candidate{name, typ, tc})
				}
				return
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(f.TypedConfig)
	return out
}

// configures reports whether a policy's field configures filter f, by the
// table. It knows only kgateway's TrafficPolicy; other kinds get no link.
func configures(p model.Ref, field string, f model.HTTPFilter) bool {
	if p.Group != kgatewayGroup || p.Kind != "TrafficPolicy" {
		return false
	}
	if name, ok := globalDisable[field]; ok && isDisableHelper(f, name) {
		return true
	}
	for i, c := range candidates(f) {
		switch {
		case field == transformationField:
			// A delegate counts when it, or the Composite holding it, is the instance.
			named := c.name == rustformationFilter || (i > 0 && f.Name == rustformationFilter)
			if named && c.typ == dynamicModuleType && runsKgatewayModule(c.config, "rustformation") {
				return true
			}
		case field == httpACLField:
			// Only the installed slot itself, never a Composite delegate.
			if i == 0 && f.Name == httpACLFilter && c.typ == dynamicModuleType && runsKgatewayModule(c.config, "http-acl") {
				return true
			}
		case field == jwtField:
			if (f.Name == "jwt" || strings.HasPrefix(f.Name, "jwt/")) && filterKind(c.typ) == "jwt_authn" {
				return true
			}
		case policyFilterKinds[field] != "" && filterKind(c.typ) == policyFilterKinds[field]:
			return true
		}
	}
	return false
}

// filterKind returns the Envoy filter kind of an HTTP filter type, e.g. "ext_authz"
// for "type.googleapis.com/envoy.extensions.filters.http.ext_authz.v3.ExtAuthz".
func filterKind(typ string) string {
	_, rest, ok := strings.Cut(typ, ".filters.http.")
	if !ok {
		return ""
	}
	kind, _, _ := strings.Cut(rest, ".")
	return kind
}

// httpACLField configures kgateway's ACL module instance (http_acl_plugin.go:22-23, 117).
const (
	httpACLField  = "httpACL"
	httpACLFilter = "dynamic_modules/http-acl"
)

// runsKgatewayModule reports whether tc, or the filter an ExtensionWithMatcher
// holds, runs filterName from kgateway's rust_module. Envoy loads a module from
// dynamic_module_config.module when set, else by name (dynamic_modules.cc:327-358);
// a module file that isn't librust_module.so, or a remote one, gets no link
// (Phase 8 #4).
func runsKgatewayModule(tc map[string]any, filterName string) bool {
	if inner, ok := tc["extension_config"].(map[string]any); ok {
		tc, _ = inner["typed_config"].(map[string]any)
	}
	lib, _ := tc["dynamic_module_config"].(map[string]any)
	if tc["filter_name"] != filterName {
		return false
	}
	// With a module set, Envoy ignores the name and loads the file.
	if mod, ok := lib["module"]; ok && mod != nil {
		m, _ := mod.(map[string]any)
		local, _ := m["local"].(map[string]any)
		file, _ := local["filename"].(string)
		return file != "" && path.Base(file) == "librust_module.so"
	}
	return lib["name"] == "rust_module"
}

// extensionFilters are the filter-name prefixes kgateway gives one filter per
// GatewayExtension, as "<prefix>/<ns>/<name>" (oauth2: oauth2.go:529-530).
var extensionFilters = []string{"ext_auth", "ext_proc", "ratelimit", "jwt", "envoy.filters.http.oauth2"}
