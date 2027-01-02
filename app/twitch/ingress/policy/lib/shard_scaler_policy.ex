# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ShardScaler.Policy do
  alias Ingress.Capacity

  def scale_up_ticks, do: 2
  def scale_down_ticks, do: 3

  def autoscale_max_shards(configured_max) do
    min(configured_max, Capacity.websocket_autoscale_max_shards())
  end

  def budget_per_window do
    max(1, Capacity.websocket_target_eps() * Capacity.load_window_seconds())
  end

  def summarize_sample(expected, results) do
    loads = for {id, {:ok, load}} <- results, do: {id, load}
    responsive = length(loads)
    total = Enum.sum(Enum.map(loads, &elem(&1, 1)))
    {id, peak} = Enum.max_by(loads, &elem(&1, 1), fn -> {nil, 0} end)

    %{
      expected_count: expected,
      responsive_count: responsive,
      missing_count: expected - responsive,
      aggregate_load: total,
      avg_load: div(total, max(responsive, 1)),
      max_load: peak,
      max_load_shard_id: if(peak > 0, do: id)
    }
  end

  def concentrated?(sample) do
    sample.responsive_count > 1 and sample.max_load > max(budget_per_window(), sample.avg_load)
  end

  def reset_ticks, do: %{low: 0, high: 0}

  def evaluate(sample, current, ticks, {minimum, maximum}) do
    ceiling = max(minimum, autoscale_max_shards(maximum))
    budget = budget_per_window()

    overloaded = sample.aggregate_load > current * budget
    can_shrink = sample.missing_count == 0 and current > minimum

    cond do
      sample.responsive_count == 0 ->
        {current, reset_ticks(), :hold}

      current < ceiling and overloaded ->
        grow(current, ticks.high + 1, sample.aggregate_load)

      not can_shrink ->
        {current, reset_ticks(), :hold}

      sample.aggregate_load <= (current - 1) * budget ->
        shrink(current, ticks.low + 1)

      true ->
        {current, reset_ticks(), :hold}
    end
  end

  defp grow(current, high, load) do
    rating = Capacity.websocket_rated_eps() * Capacity.load_window_seconds()

    if high >= scale_up_ticks() or load > current * rating do
      {current + 1, reset_ticks(), :up}
    else
      {current, %{low: 0, high: high}, :hold}
    end
  end

  defp shrink(current, low) do
    if low >= scale_down_ticks() do
      {current - 1, reset_ticks(), :down}
    else
      {current, %{low: low, high: 0}, :hold}
    end
  end

  def clamp(value, minimum, maximum), do: value |> max(minimum) |> min(maximum)
end
