// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

const (
	MaxActions               = 1000
	MaxDelayMS               = 60000
	MaxRecursionDepth        = 2
	MaxNameLength            = 64
	MaxAutomationsPerChannel = 100
	MaxDefinitionBytes       = 262144
	MaxPreviewBytes          = 4096
	RunsKept                 = 50
)

const (
	MaxCooldownSeconds       = 2_592_000
	MaxValkeyCooldownSeconds = 86_400
	MaxAgeDays               = 3650
	MaxRewardCooldown        = 604800
)

const (
	MaxTemplateLength = 500
	MaxLoginTemplate  = 100
	MaxEventFilters   = 10
	MaxFilterValue    = 100
	MaxCommandAliases = 10
	MaxListEntries    = 100
	MaxExtraLights    = 31
	MaxPatternLength  = 200
	MaxPointsAmount   = 1000000
)

const (
	MaxLightsHoldS      = 60
	MinLightsKelvin     = 2000
	MaxLightsKelvin     = 9000
	MinLightsBrightness = 1
	MaxLightsBrightness = 100
)

const (
	MaxVariableValueRunes  = 500
	MaxChannelVariables    = 200
	MaxViewerVariableNames = 200
	MaxVariableAmount      = 1_000_000_000_000_000
	MaxSavedValueRunes     = 500
	MaxTextOperandRunes    = 1000
	MaxMathExpressionRunes = 200
	MaxLoopTimes           = 100
	MinRandomBranches      = 2
	MaxRandomBranches      = 5
	MaxStepVisitsPerRun    = 4 * MaxActions
	MaxRecordedActions     = 1200
)

const (
	CodeRequired         = "required"
	CodeTooLong          = "too_long"
	CodeTooShort         = "too_short"
	CodeOutOfRange       = "out_of_range"
	CodeInvalidEnum      = "invalid_enum"
	CodeInvalidFormat    = "invalid_format"
	CodeSimpleWord       = "simple_word"
	CodeCommandExists    = "command_exists"
	CodeInvalidRegex     = "invalid_regex"
	CodeUnknownType      = "unknown_type"
	CodeUnknownField     = "unknown_field"
	CodeUnknownEventKind = "unknown_event_kind"
	CodeUnknownFilter    = "unknown_filter"
	CodeTooMany          = "too_many"
	CodeDelayBudget      = "delay_budget"
	CodeTriggerMismatch  = "trigger_mismatch"
	CodePermRequired     = "perm_required"
	CodeInvalidJSON      = "invalid_json"
	CodeUnsupportedVer   = "unsupported_version"
)
