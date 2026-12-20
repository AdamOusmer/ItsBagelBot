# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ShardScaler.PolicyTest do
  use ExUnit.Case, async: true

  alias Ingress.ShardScaler.Policy

  test "sustained load increases the target within the operator limit" do
    sample = Policy.summarize_sample(1, [{0, {:ok, Policy.budget_per_window() + 1}}])
    {1, ticks, :hold} = Policy.evaluate(sample, 1, Policy.reset_ticks(), {1, 2})
    assert {2, %{high: 0, low: 0}, :up} = Policy.evaluate(sample, 1, ticks, {1, 2})
    assert {1, _, :hold} = Policy.evaluate(sample, 1, ticks, {1, 1})
  end

  test "incomplete readings cancel a pending reduction" do
    quiet = Policy.summarize_sample(2, [{0, {:ok, 0}}, {1, {:ok, 0}}])
    partial = Policy.summarize_sample(2, [{0, {:ok, 0}}, {1, :error}])
    {2, ticks, :hold} = Policy.evaluate(quiet, 2, Policy.reset_ticks(), {1, 2})
    {2, ticks, :hold} = Policy.evaluate(quiet, 2, ticks, {1, 2})
    assert {2, %{high: 0, low: 0}, :hold} = Policy.evaluate(partial, 2, ticks, {1, 2})
    assert {1, _, :down} = Policy.evaluate(quiet, 2, ticks, {1, 2})
    assert {2, _, :hold} = Policy.evaluate(quiet, 2, ticks, {2, 2})
  end

  test "an overloaded shard is identified only when other shards report" do
    peak = Policy.budget_per_window() + 1
    results = [{0, {:ok, peak}}, {1, {:ok, 0}}, {2, {:ok, 0}}, {3, {:ok, 0}}]
    assert Policy.concentrated?(Policy.summarize_sample(4, results))
    refute Policy.concentrated?(Policy.summarize_sample(1, [{0, {:ok, peak}}]))
  end

  describe "summarize_sample/2" do
    test "even distribution attributes the max to the actual highest shard" do
      results = [{0, {:ok, 10}}, {1, {:ok, 20}}, {2, {:ok, 15}}]

      assert Policy.summarize_sample(3, results) == %{
               expected_count: 3,
               responsive_count: 3,
               missing_count: 0,
               aggregate_load: 45,
               avg_load: 15,
               max_load: 20,
               max_load_shard_id: 1
             }
    end

    test "one hot shard among idle ones is attributed to its own shard_id, not enumeration order" do
      results = [{0, {:ok, 5}}, {1, {:ok, 5}}, {2, {:ok, 500}}, {3, {:ok, 5}}]

      summary = Policy.summarize_sample(4, results)

      assert %{max_load: 500, max_load_shard_id: 2, aggregate_load: 515, responsive_count: 4} =
               summary
    end

    test "no responses produce an empty sample and keep the current target" do
      for {count, results} <- [{0, []}, {2, [{0, :error}, {1, :error}]}] do
        sample = Policy.summarize_sample(count, results)

        assert sample == %{
                 expected_count: count,
                 responsive_count: 0,
                 missing_count: count,
                 aggregate_load: 0,
                 avg_load: 0,
                 max_load: 0,
                 max_load_shard_id: nil
               }

        assert {2, %{low: 0, high: 0}, :hold} =
                 Policy.evaluate(sample, 2, %{low: 2, high: 0}, {1, 3})
      end
    end
  end
end
