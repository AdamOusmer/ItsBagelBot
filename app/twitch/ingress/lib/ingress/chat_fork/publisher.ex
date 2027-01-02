# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ChatFork.Publisher do
  use GenServer

  alias Ingress.Metrics
  alias Ingress.Nats.{CohortSender, Connections}
  alias Platform.Sift

  @connection Connections.bus()
  @fresh_ms 3_000
  @publish_timeout_ms 1_000
  @batch_size 256

  def start_link(opts \\ []), do: GenServer.start_link(__MODULE__, opts, name: __MODULE__)

  @spec publish(String.t(), map()) :: :ok
  def publish(subject, fact), do: GenServer.cast(__MODULE__, {:fact, now_ms(), subject, fact})

  @impl true
  def init(opts) do
    Process.flag(:message_queue_data, :off_heap)

    {:ok,
     %{
       senders: CohortSender.start(1),
       pending: [],
       count: 0,
       fresh_ms: Keyword.get(opts, :fresh_ms, @fresh_ms),
       publish_timeout_ms: Keyword.get(opts, :publish_timeout_ms, @publish_timeout_ms)
     }}
  end

  @impl true
  def handle_cast({:fact, _queued_at, _subject, _fact} = entry, state) do
    state = %{state | pending: [entry | state.pending], count: state.count + 1}

    if state.count >= @batch_size,
      do: {:noreply, flush(state)},
      else: {:noreply, state, 0}
  end

  @impl true
  def handle_info(:timeout, state), do: {:noreply, flush(state)}

  defp flush(state) do
    horizon = now_ms() - state.fresh_ms

    {fresh, stale} = collect(state.pending, horizon, [], 0)
    Metrics.count("ChatFork/Stale", stale)
    send_fresh(fresh, Platform.Nats.connection_pid(@connection), state)
    %{state | pending: [], count: 0}
  end

  defp collect([], _horizon, fresh, stale), do: {fresh, stale}

  defp collect([{:fact, queued_at, _, _} | rest], horizon, fresh, stale)
       when queued_at < horizon,
       do: collect(rest, horizon, fresh, stale + 1)

  defp collect([entry | rest], horizon, fresh, stale),
    do: collect(rest, horizon, [entry | fresh], stale)

  defp send_fresh([], _connection, _state), do: :ok

  defp send_fresh(fresh, nil, _state), do: Metrics.count("ChatFork/Failed", length(fresh))

  defp send_fresh(fresh, connection, state) do
    requests =
      for {:fact, _queued_at, subject, fact} <- fresh, do: {nil, subject, Sift.encode!(fact), []}

    results = CohortSender.publish(state.senders, connection, requests, state.publish_timeout_ms)
    published = Enum.count(results, &match?({_token, :ok}, &1))
    Metrics.count("ChatFork/Published", published)
    Metrics.count("ChatFork/Failed", length(results) - published)
  end

  defp now_ms, do: System.monotonic_time(:millisecond)
end
