# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ShardDistribution.Rebalance do
  alias Ingress.ShardDistribution

  def candidate(placements, nodes, owner_node, counts) do
    for {id, owner} <- placements,
        target = ShardDistribution.target_node(id, nodes),
        Map.fetch!(counts, owner_node.(owner)) > Map.get(counts, target, 0) do
      {id, owner, target}
    end
    |> Enum.min_by(fn {_, _, target} -> Map.get(counts, target, 0) end, fn -> nil end)
  end
end
