// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

const (
	gridSize  = 24
	nodeWidth = 288
	columnGap = 80
	rowGap    = 28
)

type ChoiceField struct {
	Key     string
	Source  string
	NameKey string
}

type NodeSpec struct {
	Type    string
	Kind    string
	Premium bool
	Outputs []string
	Dynamic bool
	Choices []ChoiceField
}

var flYesNo = []string{"yes", "no"}
var flOkFailure = []string{"ok", "failure"}
var flLoopPorts = []string{"body", "done"}
var flPointsSpendPorts = []string{"enough", "notEnough"}
var flNoOutputs = []string{}
var flNextOutput = []string{"next"}

var flSpecs = []NodeSpec{
	{Type: "twitch.chat.command", Kind: "trigger"},
	{Type: "twitch.chat.word", Kind: "trigger"},
	{Type: "reply.chat", Kind: "reply"},
	{Type: "reply.shoutout", Kind: "reply"},
	{Type: "reply.announce", Kind: "reply"},
	{Type: "reply.reply", Kind: "reply"},
	{Type: "reply.poll", Kind: "reply"},
	{Type: "reply.poll_end", Kind: "reply"},
	{Type: "reply.prediction", Kind: "reply"},
	{Type: "reply.prediction_end", Kind: "reply"},
	{Type: "reply.chat_mode", Kind: "reply"},
	{Type: "reply.clear_chat", Kind: "reply"},
	{Type: "reply.delete_message", Kind: "reply"},
	{Type: "reply.pin", Kind: "reply"},
	{Type: "reply.whisper", Kind: "reply"},
	{Type: "twitch.follow", Kind: "trigger"},
	{Type: "twitch.sub", Kind: "trigger"},
	{Type: "twitch.sub_gift", Kind: "trigger"},
	{Type: "twitch.cheer", Kind: "trigger"},
	{Type: "twitch.raid", Kind: "trigger"},
	{Type: "twitch.unban_request", Kind: "trigger"},
	{Type: "cond.role", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.user", Kind: "condition", Outputs: flYesNo},
	{Type: "reply.timeout", Kind: "reply"},
	{Type: "reply.unban", Kind: "reply"},
	{Type: "reply.ban", Kind: "reply"},
	{Type: "reply.mod", Kind: "reply"},
	{Type: "reply.vip", Kind: "reply"},
	{Type: "reply.unban_resolve", Kind: "reply"},
	{Type: "twitch.stream.online", Kind: "trigger"},
	{Type: "twitch.stream.offline", Kind: "trigger"},
	{Type: "twitch.ad_break", Kind: "trigger"},
	{Type: "twitch.channel_update", Kind: "trigger"},
	{Type: "reply.raid", Kind: "reply"},
	{Type: "reply.raid_cancel", Kind: "reply"},
	{Type: "reply.ad_snooze", Kind: "reply"},
	{Type: "reply.stream_info", Kind: "reply"},
	{Type: "twitch.reward", Kind: "trigger", Choices: []ChoiceField{{Key: "reward", Source: "rewards", NameKey: "rewardTitle"}}},
	{Type: "reply.points", Kind: "reply"},
	{Type: "reply.points_set", Kind: "reply"},
	{Type: "reply.counter", Kind: "reply", Choices: []ChoiceField{{Key: "counter", Source: "counters"}}},
	{Type: "reply.reward_update", Kind: "reply", Choices: []ChoiceField{{Key: "reward", Source: "manageableRewards", NameKey: "rewardTitle"}}},
	{Type: "countdown.finished", Kind: "trigger", Choices: []ChoiceField{{Key: "name", Source: "namedCountdowns"}}},
	{Type: "schedule.timer", Kind: "trigger"},
	{Type: "cond.cooldown", Kind: "condition", Outputs: flYesNo},
	{Type: "reply.countdown_start", Kind: "reply"},
	{Type: "reply.countdown_add", Kind: "reply", Choices: []ChoiceField{{Key: "name", Source: "namedCountdowns"}}},
	{Type: "reply.cooldown_add", Kind: "reply", Choices: []ChoiceField{{Key: "name", Source: "namedCooldowns"}}},
	{Type: "reply.lights", Kind: "reply", Choices: []ChoiceField{{Key: "scene", Source: "scenes", NameKey: "sceneName"}}},
	{Type: "schedule.manual", Kind: "trigger"},
	{Type: "cond.compare", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.chance", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.var", Kind: "condition", Outputs: flYesNo},
	{Type: "reply.wait", Kind: "reply"},
	{Type: "reply.loop", Kind: "reply", Outputs: flLoopPorts},
	{Type: "reply.var", Kind: "reply"},
	{Type: "reply.text", Kind: "reply"},
	{Type: "reply.math", Kind: "reply"},
	{Type: "reply.http_get", Kind: "reply", Outputs: flOkFailure},
	{Type: "reply.http_post", Kind: "reply", Outputs: flOkFailure},
	{Type: "reply.commercial", Kind: "reply"},
	{Type: "reply.marker", Kind: "reply"},
	{Type: "reply.speak", Kind: "reply", Premium: true},
	{Type: "reply.clip", Kind: "reply"},
	{Type: "reply.stop", Kind: "reply", Outputs: flNoOutputs},
	{Type: "reply.random", Kind: "reply", Dynamic: true},
	{Type: "reply.run", Kind: "reply", Choices: []ChoiceField{{Key: "automationId", Source: "recipes", NameKey: "name"}}},
	{Type: "cond.live", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.category", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.pattern", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.follow", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.accountAge", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.points", Kind: "condition", Outputs: flYesNo},
	{Type: "cond.counter", Kind: "condition", Outputs: flYesNo, Choices: []ChoiceField{{Key: "counter", Source: "counters"}}},
	{Type: "reply.redemption", Kind: "reply"},
	{Type: "reply.points_spend", Kind: "reply", Outputs: flPointsSpendPorts},
	{Type: "reply.countdown_stop", Kind: "reply", Choices: []ChoiceField{{Key: "name", Source: "namedCountdowns"}}},
	{Type: "reply.cooldown_reset", Kind: "reply", Choices: []ChoiceField{{Key: "name", Source: "namedCooldowns"}}},
}

var flSpecsByType map[string]NodeSpec

func init() {
	flSpecsByType = make(map[string]NodeSpec, len(flSpecs))
	for _, s := range flSpecs {
		flSpecsByType[s.Type] = s
	}
}

func SpecFor(nodeType string) *NodeSpec {
	s, ok := flSpecsByType[nodeType]
	if !ok {
		return nil
	}
	return &s
}

func flTruthy(v any) bool {
	switch t := v.(type) {
	case string:
		return t != ""
	case float64:
		return t != 0
	case bool:
		return t
	}
	return false
}

func flActiveRandomPathIDs(node *FlowNode) []string {
	var config FlowConfig
	if node != nil {
		config = node.Config
	}
	paths := fgActiveRandomPaths(config)
	ids := make([]string, len(paths))
	for i, p := range paths {
		ids[i] = p.ID
	}
	return ids
}

func OutputsFor(spec *NodeSpec, node *FlowNode) []string {
	if spec == nil {
		return nil
	}
	if spec.Dynamic {
		return flActiveRandomPathIDs(node)
	}
	if spec.Outputs != nil {
		return spec.Outputs
	}
	return flNextOutput
}

func IsSecondPort(spec *NodeSpec, node *FlowNode, port string) bool {
	outs := OutputsFor(spec, node)
	return len(outs) > 1 && outs[1] == port
}

func flPreviewKindIndex(kind string) int {
	switch kind {
	case "trigger":
		return 0
	case "condition":
		return 1
	default:
		return 2
	}
}

func NewFlow(name string) Flow {
	return Flow{ID: NewFlowID, Name: name, Enabled: true, Nodes: []FlowNode{}, Edges: []FlowEdge{}}
}

func UsesPremiumSteps(f Flow) bool {
	for _, node := range f.Nodes {
		if spec := SpecFor(node.Type); spec != nil && spec.Premium {
			return true
		}
	}
	return false
}
