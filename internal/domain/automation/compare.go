// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

const (
	CompareEQ       = "eq"
	CompareNE       = "ne"
	CompareGT       = "gt"
	CompareGTE      = "gte"
	CompareLT       = "lt"
	CompareLTE      = "lte"
	CompareContains = "contains"
	CompareStarts   = "starts"
)

var (
	orderedOps         = enum{CompareEQ, CompareNE, CompareGT, CompareGTE, CompareLT, CompareLTE}
	compareTemplateOps = append(slices.Clone(orderedOps), CompareContains, CompareStarts)
)

type CompareOp string

func (op CompareOp) Ordered() bool { return slices.Contains(orderedOps, string(op)) }

func (op CompareOp) Valid() bool { return slices.Contains(compareTemplateOps, string(op)) }

func (op CompareOp) Holds(order int) bool {
	switch op {
	case CompareEQ:
		return order == 0
	case CompareNE:
		return order != 0
	case CompareGT:
		return order > 0
	case CompareGTE:
		return order >= 0
	case CompareLT:
		return order < 0
	case CompareLTE:
		return order <= 0
	}
	return false
}

type CompareCondition struct {
	Left       string `json:"left"`
	Op         string `json:"op"`
	Right      string `json:"right"`
	IgnoreCase bool   `json:"ignore_case,omitempty"`
}

func checkCompare(c chk, p CompareCondition) {
	c.template("left", p.Left)
	c.oneOf("op", p.Op, compareTemplateOps)
	c.text("right", p.Right, CompareOp(p.Op).rightSpan())
}

func (op CompareOp) rightSpan() span {
	if op == CompareContains || op == CompareStarts {
		return nonEmpty(MaxTemplateLength)
	}
	return upTo(MaxTemplateLength)
}

// Passes must agree with comparePasses in web/kit/lib/automations/compare.ts; testdata/compare_cases.json pins both.
func (p CompareCondition) Passes() bool {
	if p.IgnoreCase {
		p.Left, p.Right = strings.ToLower(p.Left), strings.ToLower(p.Right)
	}
	switch p.Op {
	case CompareEQ:
		return p.Left == p.Right
	case CompareNE:
		return p.Left != p.Right
	case CompareContains:
		return p.Right != "" && strings.Contains(p.Left, p.Right)
	case CompareStarts:
		return p.Right != "" && strings.HasPrefix(p.Left, p.Right)
	}
	return p.orderedPasses()
}

func (p CompareCondition) orderedPasses() bool {
	a, okLeft := decimalValue(p.Left)
	b, okRight := decimalValue(p.Right)
	if !okLeft || !okRight {
		return false
	}
	return CompareOp(p.Op).Holds(cmp.Compare(a, b))
}

func decimalValue(s string) (float64, bool) {
	s = strings.Trim(s, " \t\r\n")
	if s == "" || strings.Trim(s, "0123456789+-.eE") != "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}
