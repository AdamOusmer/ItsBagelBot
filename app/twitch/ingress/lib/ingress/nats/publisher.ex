# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats.Publisher do
  use GenServer

  require Logger

  alias Ingress.Config.Publish, as: PublishConfig
  alias Ingress.Metrics
  alias Ingress.Nats.CohortSender
  alias Ingress.Nats.Publisher.{AckPath, Pending, Wire}
  alias Ingress.Nats.Publisher.Wire.{Atomic, Single}

  @attach_interval_ms 100
  @sweep_interval_ms 500
  @gauge_interval_ms 5_000
  @failback_poll_ms 100

  @spec enqueue(String.t(), iodata(), [{binary(), binary()}]) :: :ok | {:error, term()}
  def enqueue(subject, json, trace_headers \\ []) do
    case :persistent_term.get({__MODULE__, :n}, 0) do
      0 ->
        {:error, :not_connected}

      n ->
        index = rem(max(:erlang.system_info(:scheduler_id), 1) - 1, n)
        enqueue_from(index, n, n, subject, json, trace_headers)
    end
  end

  defp enqueue_from(index, n, remaining, subject, json, trace_headers) do
    result =
      case :persistent_term.get({__MODULE__, :ctx, index}, nil) do
        nil -> {:error, :not_connected}
        ctx -> admit(ctx, subject, json, trace_headers)
      end

    case result do
      {:error, reason} when remaining > 1 and reason in [:overloaded, :not_connected] ->
        enqueue_from(rem(index + 1, n), n, remaining - 1, subject, json, trace_headers)

      outcome ->
        outcome
    end
  end

  # A draining shard admits nothing, so enqueue/3 spills to the next shard.
  defp admit(%{draining: true}, _subject, _json, _trace_headers), do: {:error, :not_connected}

  defp admit(
         %{pid: pid, conn: conn, counter: counter, max_pending: max_pending},
         subject,
         json,
         trace_headers
       ) do
    cond do
      Pending.reserve(counter) > max_pending ->
        Pending.release(counter)
        {:error, :overloaded}

      not Process.alive?(pid) or not subscribed?(conn) ->
        Pending.release(counter)
        {:error, :not_connected}

      true ->
        enqueue_cast(pid, subject, json, trace_headers)
        :ok
    end
  end

  defp subscribed?(conn), do: is_pid(conn) and Process.alive?(conn)

  defp enqueue_cast(pid, subject, json, []), do: GenServer.cast(pid, {:enqueue, subject, json})

  defp enqueue_cast(pid, subject, json, trace_headers),
    do: GenServer.cast(pid, {:enqueue, subject, json, trace_headers})

  @doc """
  Moves this shard's BUS connection back to the node-local hub without failing a publish:
  stops admitting, waits until every admitted entry is settled, then stops the connection
  so its supervisor redials. Gives up and resumes if the shard has not drained in time.
  """
  @spec failback(non_neg_integer()) :: :ok
  def failback(index), do: GenServer.cast(process_name(index), :failback)

  @spec start_link(keyword()) :: GenServer.on_start()
  def start_link(opts) do
    index = Keyword.fetch!(opts, :index)
    GenServer.start_link(__MODULE__, opts, name: process_name(index))
  end

  @doc false
  def process_name(index), do: :"#{__MODULE__}.#{index}"

  @impl true
  def init(opts) do
    index = Keyword.fetch!(opts, :index)
    {token, prefix} = AckPath.new_inbox()

    wire = %Wire{
      table: Pending.new_table(index),
      counter: Pending.new_counter(),
      prefix: prefix,
      batch_token: token,
      senders: CohortSender.start(PublishConfig.send_concurrency()),
      max_attempts: PublishConfig.attempts(),
      call_timeout_ms: PublishConfig.call_timeout_ms()
    }

    state = initial_state(index, wire, Keyword.fetch!(opts, :conn))
    publish_context(state)

    send(self(), :connect)
    schedule(:sweep, @sweep_interval_ms)
    schedule(:gauge, @gauge_interval_ms)
    {:ok, state}
  end

  defp initial_state(index, %Wire{} = wire, connection) do
    %{
      index: index,
      connection: connection,
      wire: wire,
      sub_topic: AckPath.subscription(wire.prefix),
      sid: nil,
      conn_ref: nil,
      max_pending: PublishConfig.max_pending(),
      ack_timeout_ms: PublishConfig.ack_timeout_ms(),
      batch_hold_ms: PublishConfig.batch_hold_ms(),
      batch_size: PublishConfig.batch_size(),
      batch_wait_ms: PublishConfig.batch_wait_ms(),
      wire_mode: PublishConfig.wire(),
      batch_inflight_cap: PublishConfig.batch_inflight(),
      queues: %{},
      queue_count: 0,
      recent_subject: nil,
      failback_deadline: nil
    }
  end

  defp publish_context(state) do
    :persistent_term.put(
      {__MODULE__, :ctx, state.index},
      %{
        pid: self(),
        counter: state.wire.counter,
        prefix: state.wire.prefix,
        table: state.wire.table,
        conn: state.wire.conn,
        max_pending: state.max_pending,
        draining: not is_nil(state.failback_deadline)
      }
    )
  end

  @impl true
  def handle_cast(:failback, %{failback_deadline: nil} = state) do
    # Worst case for an admitted entry: a held batch, then every attempt timing out.
    budget = state.batch_hold_ms + state.ack_timeout_ms * state.wire.max_attempts
    state = %{state | failback_deadline: Pending.now_ms() + budget}
    publish_context(state)
    send(self(), :failback_check)
    {:noreply, state}
  end

  def handle_cast(:failback, state), do: {:noreply, state}

  def handle_cast({:enqueue, subject, json}, state) do
    enqueue_entry({subject, json, nil}, state)
  end

  def handle_cast({:enqueue, subject, json, trace_headers}, state) do
    enqueue_entry({subject, json, trace_headers, nil}, state)
  end

  defp enqueue_entry(entry, %{queue_count: 0} = state) do
    if state.batch_size == 1 or Pending.pending(state.wire.counter) == 1 do
      {:noreply, send_cohort(state, [entry])}
    else
      queue_entry(entry, state)
    end
  end

  defp enqueue_entry(entry, state), do: queue_entry(entry, state)

  defp queue_entry(entry, state) do
    subject = elem(entry, 0)

    {count, _, _} = queue = append_entry(state, subject, entry)

    state = %{
      state
      | queues: Map.put(state.queues, subject, queue),
        queue_count: state.queue_count + 1
    }

    if count >= state.batch_size do
      {:noreply, flush_subject(state, subject)}
    else
      {:noreply, state}
    end
  end

  defp append_entry(state, subject, entry) do
    case Map.get(state.queues, subject) do
      nil ->
        {1, [entry], start_window(state, subject)}

      {count, entries, token} ->
        {count + 1, [entry | entries], token}
    end
  end

  defp start_window(state, subject) do
    now = Pending.now_ms()

    case state.recent_subject do
      {^subject, until} when until > now ->
        :erlang.start_timer(state.batch_wait_ms, self(), {:flush_batch, subject})

      _ ->
        token = make_ref()
        send(self(), {:probe_batch, subject, token, now + state.batch_wait_ms})
        token
    end
  end

  @impl true
  def handle_info({:timeout, token, {:flush_batch, subject}}, state) do
    case Map.get(state.queues, subject) do
      {_, _, ^token} -> {:noreply, flush_subject(state, subject)}
      _ -> {:noreply, state}
    end
  end

  def handle_info({:probe_batch, subject, token, deadline}, state) do
    case Map.get(state.queues, subject) do
      {count, entries, ^token} when count > 1 ->
        {:noreply, finish_window(state, subject, {count, entries}, deadline)}

      {_, _, ^token} ->
        {:noreply, flush_subject(state, subject)}

      _ ->
        {:noreply, state}
    end
  end

  @impl true
  def handle_info(:connect, %{conn_ref: nil} = state), do: {:noreply, ensure_subscribed(state)}
  def handle_info(:connect, state), do: {:noreply, state}

  def handle_info({:DOWN, ref, :process, _pid, _reason}, %{conn_ref: ref} = state) do
    send(self(), :connect)
    {:noreply, %{state | sid: nil, conn_ref: nil}}
  end

  def handle_info({:DOWN, _ref, :process, _pid, _reason}, state), do: {:noreply, state}

  def handle_info({:msg, %{topic: topic, status: "503", body: ""}}, state) do
    case AckPath.parse(topic, state.wire.prefix) do
      {kind, _} = ref when kind in [:single, :batch_commit] ->
        schedule({:no_responders, ref}, 50 + :rand.uniform(50))

      _ ->
        :ok
    end

    {:noreply, state}
  end

  def handle_info({:no_responders, ref}, state),
    do: {:noreply, apply_ack(ref, :no_responders, state)}

  def handle_info({:msg, %{topic: topic, body: body}}, state),
    do: {:noreply, apply_reply(topic, body, state)}

  def handle_info(:failback_check, %{failback_deadline: nil} = state), do: {:noreply, state}

  # Settles behind every reply already queued, so delivered acks count before the drain test.
  def handle_info(:failback_check, state) do
    send(self(), :failback_settled)
    {:noreply, flush_queue(state)}
  end

  def handle_info(:failback_settled, state) do
    cond do
      state.queue_count == 0 and Pending.pending(state.wire.counter) == 0 ->
        Logger.info(
          "nats cohort publisher #{state.index} drained, reconnecting toward the node-local hub"
        )

        if subscribed?(state.wire.conn), do: Platform.Nats.stop(state.wire.conn)
        {:noreply, end_failback(state)}

      Pending.now_ms() >= state.failback_deadline ->
        Logger.warning(
          "nats cohort publisher #{state.index} did not drain in time, keeping its hub"
        )

        {:noreply, end_failback(state)}

      true ->
        schedule(:failback_check, @failback_poll_ms)
        {:noreply, state}
    end
  end

  # Expires behind every reply already queued, so a delivered ack never loses its row.
  def handle_info(:sweep, state) do
    send(self(), {:expire, Pending.now_ms()})
    {:noreply, state}
  end

  def handle_info({:expire, now}, state) do
    expired =
      Pending.expired(
        state.wire.table,
        now - state.ack_timeout_ms,
        now - state.batch_hold_ms
      )

    for row <- expired do
      row_wire(row).expire(row, state.wire)
    end

    schedule(:sweep, @sweep_interval_ms)
    {:noreply, state}
  end

  def handle_info(:gauge, state) do
    flush_counters(state.wire.counter)
    Metrics.event("Nats/PublishInflight", inflight_gauge(state))
    schedule(:gauge, @gauge_interval_ms)
    {:noreply, state}
  end

  defp end_failback(state) do
    state = %{state | failback_deadline: nil}
    publish_context(state)
    state
  end

  defp finish_window(state, subject, {count, entries}, deadline) do
    remaining = deadline - Pending.now_ms()

    if remaining > 0 do
      timer = :erlang.start_timer(remaining, self(), {:flush_batch, subject})
      %{state | queues: Map.put(state.queues, subject, {count, entries, timer})}
    else
      flush_subject(state, subject)
    end
  end

  defp flush_queue(state) do
    Enum.reduce(Map.keys(state.queues), state, &flush_subject(&2, &1))
  end

  # Per subject, never per shard: a batch spanning two streams is silently rejected and lost.
  defp flush_subject(state, subject) do
    {{count, entries, token}, queues} = Map.pop(state.queues, subject)
    Process.cancel_timer(token, async: true, info: false)
    state = %{state | queues: queues, queue_count: state.queue_count - count}
    send_cohort(state, Enum.reverse(entries))
  end

  defp send_cohort(state, entries) do
    Pending.cohort(state.wire.counter)
    cohort_wire(state, entries).send_cohort(entries, state.wire)
    %{state | recent_subject: {elem(hd(entries), 0), Pending.now_ms() + state.batch_wait_ms}}
  end

  defp cohort_wire(%{wire_mode: :atomic} = state, [_, _ | _]) do
    if Pending.batches_inflight(state.wire.counter) < state.batch_inflight_cap do
      Atomic
    else
      Pending.batch_bypassed(state.wire.counter)
      Single
    end
  end

  defp cohort_wire(_state, _entries), do: Single

  defp apply_reply(topic, body, state) do
    case AckPath.parse(topic, state.wire.prefix) do
      nil -> state
      ref -> apply_ack(ref, body, state)
    end
  end

  defp apply_ack(ref, body, state) do
    _ = ack_wire(ref).ack(ref, body, state.wire)
    state
  end

  defp ack_wire({:single, _id}), do: Single
  defp ack_wire({:batch_start, _id}), do: Atomic
  defp ack_wire({:batch_commit, _id}), do: Atomic

  defp row_wire({_id, :single, _attempts, _stamp}), do: Single
  defp row_wire({_id, :batch, _count, _stamp}), do: Atomic
  defp row_wire({_id, :batch_hold, _count, _stamp}), do: Atomic

  defp ensure_subscribed(state) do
    case Platform.Nats.connection_pid(state.connection) do
      nil ->
        schedule(:connect, @attach_interval_ms)
        state

      pid ->
        subscribe(state, pid)
    end
  catch
    :exit, _ ->
      schedule(:connect, @attach_interval_ms)
      state
  end

  defp subscribe(state, pid) do
    case Platform.Nats.subscribe(pid, self(), state.sub_topic) do
      {:ok, sid} ->
        Logger.info("nats cohort publisher #{state.index} awaiting acks")

        # A replacement registered under the same name cannot receive this subscription's acks.
        wire = %{state.wire | conn: pid}
        state = %{state | wire: wire, sid: sid, conn_ref: Process.monitor(pid)}
        publish_context(state)
        state

      other ->
        Logger.warning(
          "nats cohort publisher #{state.index} subscribe failed: #{Platform.LogFormatter.reason(other)}"
        )

        schedule(:connect, @attach_interval_ms)
        state
    end
  end

  defp inflight_gauge(state) do
    pending = Pending.pending(state.wire.counter)

    %{
      shard: state.index,
      pending: pending,
      max_pending: state.max_pending,
      utilization_pct: round(pending * 100 / state.max_pending),
      queued: state.queue_count,
      batch_size: state.batch_size,
      batches_inflight: Pending.batches_inflight(state.wire.counter)
    }
  end

  defp flush_counters(counter) do
    flush_metric(Pending.take_acked(counter), "Nats/PublishAcked")
    flush_metric(Pending.take_retried(counter), "Nats/PublishRetried")
    flush_metric(Pending.take_failed(counter), "Nats/PublishFailed")
    flush_metric(Pending.take_cohorts(counter), "Nats/PublishCohorts")
    flush_metric(Pending.take_batch_fallback(counter), "Nats/PublishBatchFallback")
    flush_metric(Pending.take_batch_bypassed(counter), "Nats/PublishBatchBypassed")

    flush_metric(
      Pending.take_batch_headers_ignored(counter),
      "Nats/PublishBatchHeadersIgnored"
    )
  end

  defp flush_metric(0, _name), do: :ok
  defp flush_metric(count, name), do: Metrics.count(name, count)

  @doc false
  @spec id_from_topic(String.t(), String.t()) :: non_neg_integer() | nil
  def id_from_topic(topic, prefix) do
    case AckPath.parse(topic, prefix) do
      {:single, id} -> id
      _ -> nil
    end
  end

  @impl true
  def terminate(_reason, state) do
    :persistent_term.erase({__MODULE__, :ctx, state.index})
    CohortSender.stop(state.wire.senders)
    :ok
  end

  defp schedule(msg, ms), do: Process.send_after(self(), msg, ms)
end
