// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

var fsLightsIdentityFields = []string{"device", "sku", "device_name"}
var fsLightsSceneFields = []string{"scene_id", "scene_name", "scene_type", "scene_instance", "scene_value"}

func fsNeutralLights(params map[string]any) map[string]any {
	out := fsClone(params)
	for _, key := range fsLightsIdentityFields {
		out[key] = setupText
	}
	delete(out, "extra_lights")
	for _, key := range fsLightsSceneFields {
		if fsStr(params[key]) != "" {
			out[key] = setupText
		}
	}
	if fsStr(out["scene_value"]) == setupText {
		out["scene_value"] = setupSceneValue
	}
	return out
}

var fsNestedAPIFields = []string{"save_as", "on_ok", "on_failure"}

func fsAPIPaths(params map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range fsNestedAPIFields {
		if v, ok := params[key]; ok {
			out[key] = v
		}
	}
	return out
}

func fsNeutralHTTPGet(params map[string]any) map[string]any {
	out := fsAPIPaths(params)
	out["url"] = setupURL
	if jp := fsList(params["json_path"]); len(jp) > 0 {
		out["json_path"] = params["json_path"]
	}
	return out
}

func fsNeutralRewardUpdate(params map[string]any) map[string]any {
	out := map[string]any{
		"reward_id":           setupRewardID,
		"reset_on_stream_end": params["reset_on_stream_end"] == true,
	}
	if v := params["enabled"]; v != nil {
		out["enabled"] = v
	} else {
		out["enabled"] = nil
	}
	if v := params["cost"]; v != nil {
		out["cost"] = v
	} else {
		out["cost"] = nil
	}
	if b, ok := params["paused"].(bool); ok {
		out["paused"] = b
	}
	if n, ok := params["cooldown_s"].(float64); ok {
		out["cooldown_s"] = n
	}
	return out
}

type fsExternalRule struct {
	Code    SetupCode
	Rewrite func(map[string]any) map[string]any
}

var fsExternalRules = map[string]fsExternalRule{
	"lights": {Code: SetupCodeLightsTarget, Rewrite: fsNeutralLights},
	"http_post": {Code: SetupCodeHTTPTarget, Rewrite: func(p map[string]any) map[string]any {
		out := fsAPIPaths(p)
		out["url"] = setupURL
		return out
	}},
	"http_get":      {Code: SetupCodeHTTPTarget, Rewrite: fsNeutralHTTPGet},
	"reward_update": {Code: SetupCodeRewardTarget, Rewrite: fsNeutralRewardUpdate},
}
