# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.AdminRpc do
  use Ingress.RpcServer, log: "admin rpc"

  alias Ingress.{Capacity, ShardInventory, ShardScaler, Singleton, TrialReceiver}
  alias Platform.Sift

  @call_timeout_ms 2_000

  @impl true
  def request(%{body: _body}) do
    {:reply, Sift.encode_to_iodata!(snapshot())}
  end

  def snapshot do
    scaler = ShardScaler.status()
    desired = scaler.desired
    nodes = [node() | Node.list()] |> Enum.uniq()
    trials = TrialReceiver.cluster_status(nodes)

    fleet = fleet(ShardInventory.by_shard(), registered_shard_ids(), desired)

    %{
      generated_at: DateTime.utc_now(),
      reporter: node(),
      nodes: nodes,
      capacity: Capacity.snapshot(length(nodes)),
      # Legacy key: older console code still reads shard_count.
      shard_count: desired,
      desired_count: desired,
      target: scaler.target,
      min_shards: scaler.min_shards,
      max_shards: scaler.max_shards,
      autoscale: scaler.autoscale,
      max_load: scaler.max_load,
      max_load_shard_id: scaler.max_load_shard_id,
      conduit_manager: manager_status(),
      inventory: fleet.inventory,
      shards: fleet.shards,
      trial_loads: Map.values(trials.loads),
      trial_burst_loads: Map.values(trials.bursts),
      trial_sockets: trials.sockets
    }
  end

  defp registered_shard_ids do
    Horde.Registry.select(Ingress.Registry, [
      {{{:shard, :"$1"}, :_, :_}, [], [:"$1"]}
    ])
  end

  def fleet(inventory_result, registered_ids, desired) do
    {availability, inventory} = availability(inventory_result)

    shards =
      (Map.keys(inventory) ++ registered_ids ++ Enum.to_list(0..(max(desired, 1) - 1)))
      |> Enum.uniq()
      |> Enum.sort()
      |> Enum.map(&shard_status(&1, inventory, availability, registered_ids))

    %{inventory: availability, shards: shards}
  end

  defp availability({:ok, inventory}), do: {"available", inventory}
  defp availability({:error, _reason}), do: {"unavailable", %{}}

  defp shard_status(shard_id, inventory, availability, registered_ids) do
    case Map.fetch(inventory, shard_id) do
      {:ok, status} -> status
      :error -> vacant_status(shard_id, availability, shard_id in registered_ids)
    end
  end

  defp vacant_status(shard_id, "unavailable", _registered),
    do: %{shard_id: shard_id, state: "unknown"}

  defp vacant_status(shard_id, "available", true),
    do: %{shard_id: shard_id, state: "unresponsive", managed: true}

  defp vacant_status(shard_id, "available", false),
    do: %{shard_id: shard_id, state: "unregistered", managed: false}

  defp manager_status do
    case Singleton.call(:conduit_manager, :status, @call_timeout_ms, &manager_silence/1) do
      %{state: _reported} = silence -> silence
      status -> Map.put(status, :state, "running")
    end
  end

  defp manager_silence(:down), do: %{state: "down"}
  defp manager_silence({:unresponsive, pid}), do: %{state: "unresponsive", node: node(pid)}
end
