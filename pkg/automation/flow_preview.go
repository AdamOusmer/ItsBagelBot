// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import "math"

type FlowPreview struct {
	N [][4]int `json:"n"`
	E [][3]int `json:"e"`
}

type flPlacedNode struct {
	node FlowNode
	spec *NodeSpec
	x, y float64
}

func flPlacedNodes(f Flow, at map[string]flPos) []flPlacedNode {
	items := make([]flPlacedNode, 0, len(f.Nodes))
	for _, node := range f.Nodes {
		spec := SpecFor(node.Type)
		pos, ok := at[node.ID]
		if spec == nil || !ok {
			continue
		}
		items = append(items, flPlacedNode{node: node, spec: spec, x: pos.X, y: pos.Y})
	}
	return items
}

func flPreviewBoxes(items []flPlacedNode) [][4]int {
	n := make([][4]int, len(items))
	if len(items) == 0 {
		return n
	}
	left, top := items[0].x, items[0].y
	for _, it := range items {
		left = math.Min(left, it.x)
		top = math.Min(top, it.y)
	}
	for i, it := range items {
		n[i] = [4]int{
			int(math.Round((it.x - left) / gridSize)),
			int(math.Round((it.y - top) / gridSize)),
			int(math.Ceil(float64(flNodeHeight(it.spec, &it.node)) / gridSize)),
			flPreviewKindIndex(it.spec.Kind),
		}
	}
	return n
}

func flPreviewWires(f Flow, items []flPlacedNode) [][3]int {
	index := make(map[string]int, len(items))
	for i, it := range items {
		index[it.node.ID] = i
	}
	e := make([][3]int, 0, len(f.Edges))
	for _, edge := range f.Edges {
		from, fromOk := index[edge.From]
		to, toOk := index[edge.To]
		if !fromOk || !toOk {
			continue
		}
		source := items[from]
		port := 0
		if IsSecondPort(source.spec, &source.node, edge.Port) {
			port = 1
		}
		e = append(e, [3]int{from, to, port})
	}
	return e
}

func PreviewFlow(f Flow) FlowPreview {
	items := flPlacedNodes(f, flTidy(f))
	return FlowPreview{N: flPreviewBoxes(items), E: flPreviewWires(f, items)}
}
