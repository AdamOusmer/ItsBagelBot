# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.Nats.Pull do
  @moduledoc "Supervised JetStream pull consumer with batch pulls, re-attach and drain support."
  use GenServer

  alias Platform.{Backoff, Nats}
  alias Platform.Nats.{Ack, Planes}

  @required [:name, :stream, :durable, :handler, :task_supervisor]
  @defaults [plane: :jetstream, batch: 16, expires_ns: 25_000_000_000, inbox_prefix: "_INBOX"]
  @first_pull_ns 250_000_000
  @heartbeat_ns 3_000_000_000
  @guard_slack_ms 1_000
  @paused_nak_ns 250_000_000

  def start_link(opts) do
    Enum.each(@required, &Keyword.fetch!(opts, &1))
    config = @defaults |> Keyword.merge(opts) |> Map.new()
    GenServer.start_link(__MODULE__, config, name: config.name)
  end

  def child_spec(opts) do
    %{id: {__MODULE__, Keyword.fetch!(opts, :name)}, start: {__MODULE__, :start_link, [opts]}}
  end

  def pause(server), do: GenServer.call(server, :pause)

  def await_idle(server, timeout_ms),
    do: GenServer.call(server, {:await_idle, timeout_ms}, timeout_ms + 1_000)

  def attached?(server) do
    GenServer.call(server, :attached?, 500)
  catch
    :exit, _ -> false
  end

  @impl true
  def init(config) do
    send(self(), :attach)

    {:ok,
     %{
       config: config,
       conn: nil,
       monitor: nil,
       retry: nil,
       attempts: 0,
       sid: nil,
       inbox: nil,
       guard: nil,
       heartbeats: false,
       remaining: 0,
       completed: 0,
       ready: false,
       paused: false,
       tasks: %{},
       waiters: []
     }}
  end

  @impl true
  def handle_call(:pause, _from, state) do
    if state.ready, do: emit(state, :pause)
    {:reply, :ok, %{state | paused: true, ready: false}}
  end

  def handle_call(:attached?, _from, state), do: {:reply, state.ready, state}

  def handle_call({:await_idle, _timeout_ms}, _from, %{tasks: tasks} = state)
      when map_size(tasks) == 0,
      do: {:reply, :ok, state}

  def handle_call({:await_idle, timeout_ms}, from, state) do
    Process.send_after(self(), {:idle_timeout, from}, timeout_ms)
    {:noreply, %{state | waiters: [from | state.waiters]}}
  end

  @impl true
  def handle_info(:attach, %{paused: true} = state), do: {:noreply, %{state | retry: nil}}

  def handle_info(:attach, %{sid: sid} = state) when sid != nil,
    do: {:noreply, %{state | retry: nil}}

  def handle_info(:attach, state) do
    state = %{state | retry: nil}

    with %Planes{} = conn <- Planes.connection(state.config.plane),
         :ok <- consumer_exists(state.config, conn),
         inbox = inbox(state.config.inbox_prefix),
         {:ok, sid} <- Planes.subscribe(conn, self(), inbox) do
      monitor = Process.monitor(conn.pid)
      {:noreply, pull(%{state | conn: conn, monitor: monitor, sid: sid, inbox: inbox})}
    else
      _ ->
        {:noreply, schedule_attach(state)}
    end
  end

  def handle_info(
        {:msg, %{sid: sid, gnat: pid} = message},
        %{sid: sid, conn: %{pid: pid}} = state
      ),
      do: {:noreply, receive_message(message, state)}

  def handle_info({:msg, %{reply_to: "$JS.ACK." <> _ = ack}}, state) do
    Ack.nak(state.config.plane, ack)
    {:noreply, state}
  end

  def handle_info({:timeout, ref, :guard}, %{guard: ref} = state) do
    emit(state, :status, %{status: "stall"})
    {:noreply, detach(state)}
  end

  def handle_info({ref, _result}, %{tasks: tasks} = state) when is_map_key(tasks, ref) do
    Process.demonitor(ref, [:flush])
    {:noreply, finish_task(ref, state)}
  end

  def handle_info({:DOWN, ref, :process, _pid, _reason}, %{tasks: tasks} = state)
      when is_map_key(tasks, ref),
      do: {:noreply, finish_task(ref, state)}

  def handle_info({:DOWN, ref, :process, _pid, _reason}, %{monitor: ref} = state),
    do: {:noreply, disconnected(state)}

  def handle_info({:idle_timeout, from}, state) do
    if from in state.waiters do
      GenServer.reply(from, {:error, :timeout})
      {:noreply, %{state | waiters: List.delete(state.waiters, from)}}
    else
      {:noreply, state}
    end
  end

  def handle_info(_message, state), do: {:noreply, state}

  defp nak_paused(%{reply_to: "$JS.ACK." <> _ = ack}, state) do
    Ack.nak(state.config.plane, ack, @paused_nak_ns)
    emit(state, :paused_nak)
  end

  defp nak_paused(_message, _state), do: :ok

  defp receive_message(%{status: "100"}, state), do: watchdog(state, @heartbeat_ns * 2)

  defp receive_message(%{status: status}, state) when is_binary(status) do
    emit(state, :status, %{status: status})
    receive_status(status, state)
  end

  defp receive_message(message, %{paused: true} = state) do
    nak_paused(message, state)
    advance(state)
  end

  defp receive_message(message, state), do: advance(run(message, confirm(state)))

  defp advance(%{remaining: 1} = state), do: next_batch(state)

  defp advance(state) do
    state = if state.heartbeats, do: watchdog(state, 2 * @heartbeat_ns), else: state
    %{state | remaining: state.remaining - 1}
  end

  defp consumer_exists(config, conn) do
    subject = "$JS.API.CONSUMER.INFO.#{config.stream}.#{config.durable}"

    with {:ok, %{body: body}} <-
           Planes.jetstream_request({subject, "", [receive_timeout: 2_000]}, conn),
         {:ok, %{"config" => _}} <- Jason.decode(body) do
      :ok
    end
  end

  defp receive_status("408", state), do: next_batch(confirm(state))
  defp receive_status(_status, state), do: detach(state)

  defp confirm(%{paused: true} = state), do: state
  defp confirm(%{ready: true} = state), do: state

  defp confirm(state) do
    emit(state, :attach)
    %{state | ready: true, attempts: 0}
  end

  defp detach(state) do
    Process.demonitor(state.monitor, [:flush])
    Planes.unsubscribe(state.conn, state.sid)
    disconnected(state)
  end

  defp disconnected(state) do
    emit(state, :detach)
    cancel_guard(state)
    state = %{state | conn: nil, monitor: nil, sid: nil, guard: nil, remaining: 0, ready: false}
    schedule_attach(state)
  end

  defp schedule_attach(%{paused: true} = state), do: state

  defp schedule_attach(%{retry: nil} = state) do
    attempts = state.attempts + 1
    delay = Backoff.jittered_ms(attempts, 500, 7_000, 4)
    %{state | attempts: attempts, retry: Process.send_after(self(), :attach, delay)}
  end

  defp schedule_attach(state), do: state

  defp emit(state, event, metadata \\ %{}) do
    :telemetry.execute(
      [:platform, :nats, :pull, event],
      %{count: 1},
      Map.put(metadata, :name, state.config.name)
    )
  end

  defp run(message, %{config: config} = state) do
    task =
      Task.Supervisor.async_nolink(config.task_supervisor, fn -> config.handler.(message) end)

    %{state | tasks: Map.put(state.tasks, task.ref, true)}
  end

  defp finish_task(ref, state) do
    state = %{state | tasks: Map.delete(state.tasks, ref), completed: state.completed + 1}
    state = if map_size(state.tasks) == 0, do: release(state), else: state
    if state.remaining == 0, do: pull(state), else: state
  end

  defp release(state) do
    Enum.each(state.waiters, &GenServer.reply(&1, :ok))
    %{state | waiters: []}
  end

  defp inbox(prefix),
    do: prefix <> "." <> Base.url_encode64(:crypto.strong_rand_bytes(18), padding: false)

  defp next_batch(%{paused: true} = state), do: detach(state)

  defp next_batch(state) do
    cancel_guard(state)
    pull(%{state | guard: nil, remaining: 0})
  end

  defp pull(%{paused: true} = state), do: state
  defp pull(%{sid: nil} = state), do: state

  defp pull(%{config: config, completed: completed} = state) do
    free = config.batch - map_size(state.tasks)
    demand = min(config.batch, max(free, completed + div(completed, 2)))
    if demand > 0, do: request(state, demand), else: state
  end

  defp request(%{config: config} = state, batch) do
    subject = "$JS.API.CONSUMER.MSG.NEXT.#{config.stream}.#{config.durable}"
    expires = if state.ready, do: config.expires_ns, else: min(config.expires_ns, @first_pull_ns)
    params = request_body(batch, expires)
    body = Jason.encode!(params)

    case Nats.publish(state.conn.pid, subject, body, reply_to: state.inbox) do
      :ok ->
        state = %{
          state
          | remaining: batch,
            completed: 0,
            heartbeats: Map.has_key?(params, :idle_heartbeat)
        }

        watchdog(state, min(expires, 2 * @heartbeat_ns))

      {:error, _reason} ->
        detach(state)
    end
  end

  defp request_body(batch, expires) when expires >= 2 * @heartbeat_ns,
    do: %{batch: batch, expires: expires, idle_heartbeat: @heartbeat_ns}

  defp request_body(batch, expires), do: %{batch: batch, expires: expires}

  defp watchdog(state, timeout_ns) do
    cancel_guard(state)
    timeout_ms = div(timeout_ns, 1_000_000) + @guard_slack_ms
    %{state | guard: :erlang.start_timer(timeout_ms, self(), :guard)}
  end

  defp cancel_guard(%{guard: nil}), do: :ok
  defp cancel_guard(state), do: Process.cancel_timer(state.guard)
end
