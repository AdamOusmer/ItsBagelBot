# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Squash.Window do
  use GenServer

  alias Ingress.Config.Squash, as: SquashConfig
  alias Ingress.{Nats, Squash, Trace}

  def observe(server, entry) do
    key = Squash.cohort_key(entry)
    owner = partition(server, key)
    GenServer.call(owner, {:observe, key, entry, Trace.hold()}, :infinity)
  catch
    :exit, {:noproc, _} -> :first
  end

  defp partition(Squash, key) do
    names = :persistent_term.get({Squash, :partitions}, {Squash})
    elem(names, :erlang.phash2(key, tuple_size(names)))
  end

  defp partition(server, _key), do: server

  @impl true
  def init(opts) do
    state = %{
      windows: %{},
      window_ms: Keyword.get(opts, :window_ms) || SquashConfig.window_ms(),
      max_senders: Keyword.get(opts, :max_senders) || SquashConfig.max_senders(),
      sweep_ms: Keyword.get(opts, :sweep_ms) || SquashConfig.sweep_ms(),
      publish: Keyword.get(opts, :publish, &Nats.publish_acked/3)
    }

    Process.send_after(self(), :sweep, state.sweep_ms)
    {:ok, state}
  end

  @impl true
  def handle_call({:observe, key, entry, trace}, _from, state) do
    now = now_ms()

    case Map.get(state.windows, key) do
      {deadline, cohort} when deadline > now ->
        {base, sender} = Squash.duplicate_parts(entry)
        batch = append(cohort, base, sender, trace)
        {:reply, :buffered, collect(state, key, deadline, batch)}

      expired ->
        flush(expired, state)
        windows = Map.put(state.windows, key, {now + state.window_ms, nil})
        {:reply, :first, %{state | windows: windows}}
    end
  end

  defp append(nil, base, sender, trace) do
    %{base: base, senders: [sender], count: 1, trace: trace}
  end

  defp append(cohort, _base, sender, trace) do
    %{
      cohort
      | senders: [sender | cohort.senders],
        count: cohort.count + 1,
        trace: cohort.trace || trace
    }
  end

  defp collect(state, key, deadline, batch) do
    if batch.count >= state.max_senders do
      Squash.emit(batch, state)
      %{state | windows: Map.delete(state.windows, key)}
    else
      %{state | windows: Map.put(state.windows, key, {deadline, batch})}
    end
  end

  @impl true
  def handle_info(:sweep, state) do
    now = now_ms()

    windows =
      Enum.reduce(state.windows, state.windows, fn
        {key, {deadline, _} = window}, acc when deadline <= now ->
          flush(window, state)
          Map.delete(acc, key)

        _, acc ->
          acc
      end)

    Process.send_after(self(), :sweep, state.sweep_ms)
    {:noreply, %{state | windows: windows}}
  end

  defp flush(nil, _state), do: :ok
  defp flush({_, nil}, _state), do: :ok
  defp flush({_, batch}, state), do: Squash.emit(batch, state)

  defp now_ms, do: System.monotonic_time(:millisecond)
end
