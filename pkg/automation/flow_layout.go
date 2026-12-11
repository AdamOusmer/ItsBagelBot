// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"math"
	"sort"
)

const (
	flHeaderH = 84
	flRowH    = 32
	flFootH   = 6
	flInputY  = flHeaderH / 2
)

func flNodeHeight(spec *NodeSpec, node *FlowNode) int {
	ports := len(OutputsFor(spec, node))
	if ports > 1 {
		return flHeaderH + ports*flRowH + flFootH
	}
	return flHeaderH
}

func flPortY(spec *NodeSpec, port string, node *FlowNode) int {
	outs := OutputsFor(spec, node)
	if len(outs) < 2 {
		return flInputY
	}
	index := 0
	for i, o := range outs {
		if o == port {
			index = i
			break
		}
	}
	return flHeaderH + index*flRowH + flRowH/2
}

func flIsTriggerType(nodeType string) bool {
	spec := SpecFor(nodeType)
	return spec != nil && spec.Kind == "trigger"
}

type flPos struct{ X, Y float64 }

type flEdgeIndex struct {
	nodes    map[string]FlowNode
	incoming map[string][]FlowEdge
	outgoing map[string][]FlowEdge
}

func flBuildIndex(flow Flow) flEdgeIndex {
	idx := flEdgeIndex{nodes: map[string]FlowNode{}, incoming: map[string][]FlowEdge{}, outgoing: map[string][]FlowEdge{}}
	for _, n := range flow.Nodes {
		idx.nodes[n.ID] = n
	}
	for _, e := range flow.Edges {
		idx.incoming[e.To] = append(idx.incoming[e.To], e)
		idx.outgoing[e.From] = append(idx.outgoing[e.From], e)
	}
	return idx
}

func flRelax(idx flEdgeIndex, col map[string]int, edge FlowEdge) {
	from, ok := col[edge.From]
	if !ok {
		return
	}
	target, ok := idx.nodes[edge.To]
	if !ok || flIsTriggerType(target.Type) {
		return
	}
	if cur, exists := col[edge.To]; exists && cur >= from+1 {
		return
	}
	col[edge.To] = from + 1
}

func flDeepest(col map[string]int) int {
	deepest := -1
	for _, v := range col {
		deepest = max(deepest, v)
	}
	return deepest
}

func flSettleColumns(flow Flow, col map[string]int) map[string]int {
	deepest := flDeepest(col)
	bound := len(flow.Nodes)
	for _, n := range flow.Nodes {
		v, ok := col[n.ID]
		if !ok {
			v = deepest + 1
		}
		col[n.ID] = min(v, bound)
	}
	return col
}

func flColumns(flow Flow, idx flEdgeIndex) map[string]int {
	col := map[string]int{}
	remaining := map[string]int{}
	pending := make([]string, 0, len(flow.Nodes))
	for _, n := range flow.Nodes {
		if flIsTriggerType(n.Type) {
			col[n.ID] = 0
		}
		remaining[n.ID] = len(idx.incoming[n.ID])
		if remaining[n.ID] == 0 {
			pending = append(pending, n.ID)
		}
	}
	for i := 0; i < len(pending); i++ {
		pending = append(pending, flReleaseOutgoing(idx, col, remaining, pending[i])...)
	}
	return flSettleColumns(flow, col)
}

func flReleaseOutgoing(idx flEdgeIndex, col, remaining map[string]int, id string) []string {
	var freed []string
	for _, edge := range idx.outgoing[id] {
		flRelax(idx, col, edge)
		remaining[edge.To]--
		if remaining[edge.To] == 0 {
			freed = append(freed, edge.To)
		}
	}
	return freed
}

type flLayer struct {
	IDs    []string
	Column int
}

func flLayersOf(flow Flow, col map[string]int) []flLayer {
	maxCol := 0
	for _, v := range col {
		if v > maxCol {
			maxCol = v
		}
	}
	layers := make([]flLayer, maxCol+1)
	for i := range layers {
		layers[i].Column = i
	}
	for _, n := range flow.Nodes {
		c := col[n.ID]
		layers[c].IDs = append(layers[c].IDs, n.ID)
	}
	return layers
}

type flBoard struct {
	ByID    map[string]FlowNode
	CenterY map[string]float64
	Result  map[string]flPos
}

func flSpecOf(node FlowNode, ok bool) (*NodeSpec, *FlowNode) {
	if !ok {
		return nil, nil
	}
	return SpecFor(node.Type), &node
}

func flHeightOf(board *flBoard, id string) int {
	node, ok := board.ByID[id]
	spec, nodePtr := flSpecOf(node, ok)
	return flNodeHeight(spec, nodePtr)
}

func flPortIndex(board *flBoard, edge FlowEdge) int {
	node, ok := board.ByID[edge.From]
	spec, nodePtr := flSpecOf(node, ok)
	outs := OutputsFor(spec, nodePtr)
	for i, o := range outs {
		if o == edge.Port {
			return i
		}
	}
	return 0
}

func flOrderKey(board *flBoard, idx flEdgeIndex, layer flLayer, i int) float64 {
	id := layer.IDs[i]
	var incoming []FlowEdge
	for _, e := range idx.incoming[id] {
		if _, ok := board.CenterY[e.From]; ok {
			incoming = append(incoming, e)
		}
	}
	if layer.Column == 0 || len(incoming) == 0 {
		return float64(i)
	}
	total := 0.0
	for _, e := range incoming {
		total += board.CenterY[e.From] + float64(flPortIndex(board, e))*0.001
	}
	return total / float64(len(incoming))
}

func flSortLayer(board *flBoard, idx flEdgeIndex, layer flLayer) {
	keys := make(map[string]float64, len(layer.IDs))
	for i, id := range layer.IDs {
		keys[id] = flOrderKey(board, idx, layer, i)
	}
	sort.SliceStable(layer.IDs, func(a, b int) bool { return keys[layer.IDs[a]] < keys[layer.IDs[b]] })
}

func flFeedsInto(board *flBoard, idx flEdgeIndex, layer flLayer) []float64 {
	var feeds []float64
	for _, id := range layer.IDs {
		for _, e := range idx.incoming[id] {
			from, ok := board.Result[e.From]
			if !ok {
				continue
			}
			node, nok := board.ByID[e.From]
			spec, nodePtr := flSpecOf(node, nok)
			feeds = append(feeds, from.Y+float64(flPortY(spec, e.Port, nodePtr)))
		}
	}
	return feeds
}

func flSnap(v float64) float64 { return math.Floor(v/gridSize+0.5) * gridSize }

func flStartY(board *flBoard, idx flEdgeIndex, layer flLayer) float64 {
	total := 0.0
	for _, id := range layer.IDs {
		total += float64(flHeightOf(board, id))
	}
	if len(layer.IDs) > 1 {
		total += rowGap * float64(len(layer.IDs)-1)
	}
	feeds := flFeedsInto(board, idx, layer)
	feed := 0.0
	if len(feeds) > 0 {
		sum := 0.0
		for _, v := range feeds {
			sum += v
		}
		feed = sum / float64(len(feeds))
	}
	if len(layer.IDs) == 1 && len(feeds) > 0 {
		return feed - float64(flInputY)
	}
	return flSnap(feed - total/2)
}

func flPlaceLayer(board *flBoard, idx flEdgeIndex, layer flLayer) {
	y := flStartY(board, idx, layer)
	for _, id := range layer.IDs {
		h := float64(flHeightOf(board, id))
		board.CenterY[id] = y + h/2
		board.Result[id] = flPos{X: flSnap(float64(layer.Column) * (nodeWidth + columnGap)), Y: y}
		y = math.Ceil((y+h+rowGap)/gridSize) * gridSize
	}
}

func flTidy(flow Flow) map[string]flPos {
	idx := flBuildIndex(flow)
	board := &flBoard{ByID: map[string]FlowNode{}, CenterY: map[string]float64{}, Result: map[string]flPos{}}
	for _, n := range flow.Nodes {
		board.ByID[n.ID] = n
	}
	col := flColumns(flow, idx)
	for _, layer := range flLayersOf(flow, col) {
		flSortLayer(board, idx, layer)
		flPlaceLayer(board, idx, layer)
	}
	return board.Result
}
