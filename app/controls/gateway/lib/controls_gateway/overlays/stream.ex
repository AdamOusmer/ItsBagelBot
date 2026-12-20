# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Stream do
  @moduledoc "One SSE stream for the visual overlay and the TTS overlay."

  require Logger

  alias ControlsGateway.{Chat, Metrics, Overlay, SignedCookie, Subjects, Tts}
  alias ControlsGateway.Overlays.{Pending, Presence, Protocol, Usage}
  alias Platform.Nats.Planes

  @ping_ms Protocol.heartbeat_ms()
  @check_ms 300_000
  @invalidate_ms 1_000
  @recheck_ms 15_000
  @retry_ms 1_000..3_000
  @status_retry_after "15"
  @unavailable_retry_ms 15_000..30_000
  @planes_retry_after "1"
  @force_close_ms 10_000
  @down_grace_ms 1_000
  @reconnect_max_ms 1_500
  @ping_frame ": ping\n\n"
  @songs "songqueue"
  @accepted ~s({"accepted":true})
  @labels %{overlay: "Overlay", tts: "TTS"}
  @streams ControlsGateway.Streams

  def open(req, kind, session, headers) do
    base = %{kind: kind, session: session}

    with %Planes{} = jetstream <- Planes.connection(:jetstream),
         %Planes{} = rpc <- Planes.connection(:rpc) do
      admit(req, headers, Map.merge(base, %{jetstream: jetstream, rpc: rpc}))
    else
      nil -> planes_missing(req, headers, base)
    end
  end

  def status(kind, session) do
    with %Planes{} <- Planes.connection(:jetstream),
         %Planes{} <- Planes.connection(:rpc) do
      link_status(kind, session)
    else
      nil -> {503, @planes_retry_after}
    end
  end

  defp link_status(kind, session) do
    case check(kind, session, :rpc) do
      {:ok, _link} ->
        {200, nil}

      {:denied, reason} ->
        Logger.info(
          "#{label(kind)} link no longer valid",
          reason: Platform.LogFormatter.reason(reason)
        )

        {204, nil}

      :unavailable ->
        Logger.warning("#{label(kind)} events status unavailable")
        {503, @status_retry_after}
    end
  end

  defp admit(req, headers, state) do
    with {:ok, _} <- register_early(state),
         {:ok, revoked_sid} <- watch_revocation(state),
         {:ok, link} <- check(state.kind, state.session, state.rpc),
         {:ok, offers} <- subscribe_offers(state, link),
         {:ok, support_sid} <- subscribe_support(state, link),
         {:ok, presence_sid} <- answer_presence(state) do
      sids = %{support_sid: support_sid, revoked_sid: revoked_sid, presence_sid: presence_sid}
      state = Map.merge(state, Map.merge(link, Map.merge(offers, sids)))
      start(req, headers, state)
    else
      {:denied, reason} -> denied(req, headers, state, reason)
      other -> unavailable(req, headers, state, other)
    end
  end

  defp register_early(%{kind: :tts, session: session}),
    do: Registry.register(@streams, session.user_id, nil)

  defp register_early(_state), do: {:ok, nil}

  defp register_late(%{kind: :overlay} = state) do
    {:ok, _} = Registry.register(@streams, state.user_id, nil)
    send(self(), :check)
  end

  defp register_late(_state), do: :ok

  defp subscribe_support(%{kind: :overlay, rpc: rpc}, link) do
    Planes.subscribe(rpc, self(), Subjects.overlay_support(link.user_id, link.overlay_id))
  end

  defp subscribe_support(_state, _link), do: {:ok, nil}

  defp subscribe_offers(state, %{user_id: user_id, accepts: accepts}) when is_binary(accepts) do
    group = [queue_group: queue_group(state.kind, accepts)]

    with {:ok, offer_sid} <-
           Planes.subscribe(
             state.jetstream,
             self(),
             Subjects.overlay_session(user_id, accepts),
             group
           ),
         {:ok, state_sid} <- subscribe_state(state, user_id, accepts) do
      {:ok, %{offer_sid: offer_sid, state_sid: state_sid}}
    end
  end

  defp subscribe_offers(_state, _link), do: {:ok, %{offer_sid: nil, state_sid: nil}}

  defp subscribe_state(state, user_id, template) when template in [@songs, "mcsr"],
    do: Planes.subscribe(state.jetstream, self(), Subjects.overlay_state(user_id))

  defp subscribe_state(_state, _user_id, _accepts), do: {:ok, nil}

  defp queue_group(:tts, _template), do: "tts"
  defp queue_group(:overlay, template), do: "overlay.#{template}"

  defp answer_presence(%{kind: :tts, session: session, jetstream: jetstream}),
    do:
      Planes.subscribe(jetstream, self(), Subjects.tts_presence(session.user_id),
        queue_group: "presence"
      )

  defp answer_presence(_state), do: {:ok, nil}

  defp watch_revocation(%{kind: :tts, session: session, rpc: rpc}),
    do: Planes.subscribe(rpc, self(), "controls.tts.revoked.#{session.user_id}")

  defp watch_revocation(_state), do: {:ok, nil}

  defp check(:overlay, session, _rpc) do
    with {:ok, overlay} <- Overlay.Nats.check(session) do
      {:ok,
       %{
         user_id: overlay.user_id,
         overlay_id: overlay.overlay_id,
         accepts: accepts(overlay.document),
         usage: overlay.usage,
         chat: Chat.wanted?(overlay.document),
         revision: overlay.revision
       }}
    end
  end

  defp check(:tts, session, rpc) do
    case Tts.Nats.check(session, rpc) do
      true -> {:ok, tts_link(session)}
      false -> {:denied, :check_failed}
      :unavailable -> :unavailable
    end
  end

  defp tts_link(session),
    do: %{user_id: session.user_id, accepts: "tts", usage: Usage.tts(), revision: nil}

  defp accepts(document), do: unless(Chat.wanted?(document), do: document["template"])

  defp start(req, headers, state) do
    state =
      Map.merge(state, %{
        monitor: Process.monitor(state.jetstream.pid),
        rpc_monitor: Process.monitor(state.rpc.pid),
        pending: Pending.start(self(), state.user_id, state.jetstream)
      })

    register_late(state)
    Metrics.count("Stream/Opened")
    Logger.info("#{label(state.kind)} events stream opened")

    req = :cowboy_req.stream_reply(200, event_headers(headers), req)
    initial = [initial_frame(@retry_ms), Protocol.encode({:ready, state})]
    :ok = :cowboy_req.stream_body(initial, :nofin, req)
    Usage.opened(state)
    Process.send_after(self(), :ping, @ping_ms)
    state = schedule_check(state)
    announce_presence(state)
    {:cowboy_loop, req, Chat.follow(state), :hibernate}
  end

  defp announce_presence(%{kind: :overlay, accepts: accepts} = state) when is_binary(accepts),
    do: Presence.start(self(), state.user_id, accepts)

  defp announce_presence(_state), do: nil

  defp planes_missing(req, headers, %{kind: kind}) do
    Logger.warning("#{label(kind)} events planes unavailable")
    headers = Map.put(headers, "retry-after", @planes_retry_after)
    {:ok, :cowboy_req.reply(503, headers, req), nil}
  end

  defp denied(req, headers, %{kind: kind}, reason) do
    Logger.info(
      "#{label(kind)} events link no longer valid",
      reason: Platform.LogFormatter.reason(reason)
    )

    {:ok, :cowboy_req.reply(204, headers, req), nil}
  end

  defp unavailable(req, headers, %{kind: kind}, other) do
    Logger.warning(
      "#{label(kind)} events unavailable",
      reason: Platform.LogFormatter.reason(other)
    )

    body = initial_frame(@unavailable_retry_ms)

    {:ok, :cowboy_req.reply(200, event_headers(headers), body, req), nil}
  end

  def info(
        {:msg, %{sid: sid, gnat: pid, reply_to: reply, body: body}},
        req,
        %{kind: :overlay, support_sid: sid, rpc: %{pid: pid}} = state
      )
      when is_binary(reply) do
    case Protocol.support(body) do
      {:ok, frame} ->
        :ok = :cowboy_req.stream_body(frame, :nofin, req)
        Planes.publish(state.rpc, reply, ~s({"sent":true}))

      :error ->
        Planes.publish(state.rpc, reply, ~s({"sent":false}))
    end

    continue(req, state)
  end

  def info({:msg, %{sid: sid, gnat: pid}}, req, %{revoked_sid: sid, rpc: %{pid: pid}} = state),
    do: stop(req, state, :revoked)

  def info(
        {:msg, %{sid: sid, gnat: pid, reply_to: reply}},
        req,
        %{jetstream: %{pid: pid}, presence_sid: sid} = state
      )
      when is_binary(reply) do
    Planes.publish(state.jetstream, reply, @accepted)
    continue(req, state)
  end

  def info(
        {:msg, %{sid: sid, gnat: pid, body: body}},
        req,
        %{jetstream: %{pid: pid}, state_sid: sid} = state
      ),
      do: forward_state(body, req, state)

  def info(
        {:msg, %{sid: sid, gnat: pid, reply_to: reply} = message},
        req,
        %{jetstream: %{pid: pid}} = state
      )
      when is_binary(reply) and sid == state.offer_sid,
      do: offer(message, req, state)

  def info({:DOWN, ref, :process, _pid, _reason}, req, state)
      when ref == state.monitor or ref == state.rpc_monitor,
      do: down(req, state, down_reason(ref, state))

  def info({:reconnect, after_ms, reason}, req, state),
    do: reconnect(req, state, {after_ms, reason}, env_ms(:stream_force_close_ms, @force_close_ms))

  def info({:force_close, reason}, req, state), do: stop(req, state, reason)

  def info(:ping, req, state) do
    :ok = :cowboy_req.stream_body(Protocol.encode(:heartbeat), :nofin, req)
    Usage.active(state, div(@ping_ms, 1000))
    Process.send_after(self(), :ping, @ping_ms)
    continue(req, state)
  end

  def info({:timeout, timer, :check}, req, %{check_timer: timer} = state),
    do: revalidate(req, state)

  def info(:check, req, state) do
    Process.cancel_timer(state.check_timer)
    revalidate(req, state)
  end

  def info(:link_changed, req, state) do
    case Process.read_timer(state.check_timer) do
      ms when is_integer(ms) and ms > @invalidate_ms ->
        Process.cancel_timer(state.check_timer)
        continue(req, schedule(state, Platform.Backoff.between_ms(100, @invalidate_ms)))

      _ ->
        continue(req, state)
    end
  end

  def info({:chat, _watch, _frame} = batch, req, state) do
    :ok = Chat.write(batch, req, state)
    continue(req, state)
  end

  def info({:DOWN, watch, :process, _pid, _reason}, req, %{chat_watch: watch} = state),
    do: down(req, state, :chat_down)

  def info(_message, req, state), do: continue(req, state)

  defp revalidate(req, state), do: settle_verdict(verdict(state), req, state)

  defp settle_verdict({:ok, %{accepts: accepts} = link}, req, %{accepts: accepts} = state) do
    state =
      state |> Map.merge(Map.take(link, [:usage, :chat])) |> Chat.follow() |> schedule_check()

    announce(req, state, link.revision)
  end

  defp settle_verdict({:ok, _link}, req, state) do
    after_ms = Platform.Backoff.between_ms(0, @reconnect_max_ms)

    reconnect(
      req,
      state,
      {after_ms, :template_changed},
      env_ms(:stream_force_close_ms, @force_close_ms)
    )
  end

  defp settle_verdict(:unavailable, req, state), do: continue(req, schedule(state, recheck_ms()))
  defp settle_verdict({:denied, reason}, req, state), do: stop(req, state, reason)

  defp down(req, state, reason) when reason in [:rpc_down, :chat_down] do
    close_ms = env_ms(:stream_force_close_ms, @force_close_ms)

    reconnect(
      req,
      state,
      {Platform.Backoff.between_ms(0, @reconnect_max_ms), reason},
      close_ms
    )
  end

  defp down(req, state, :nats_down) do
    after_ms = Platform.Backoff.between_ms(0, @reconnect_max_ms)
    close_ms = after_ms + env_ms(:stream_down_grace_ms, @down_grace_ms)
    reconnect(req, state, {after_ms, :nats_down}, close_ms)
  end

  defp reconnect(req, %{close_timer: timer} = state, {_after_ms, reason}, close_ms) do
    case Process.read_timer(timer) do
      remaining when is_integer(remaining) and remaining > close_ms ->
        Process.cancel_timer(timer)
        schedule_close(req, state, reason, close_ms)

      _ ->
        continue(req, state)
    end
  end

  defp reconnect(req, state, {after_ms, reason}, close_ms) do
    Metrics.count("Stream/Reconnect/#{reason}")
    announce_reconnect(req, state, after_ms)
    schedule_close(req, state, reason, close_ms)
  end

  defp schedule_close(req, state, reason, close_ms) do
    timer = Process.send_after(self(), {:force_close, reason}, close_ms)
    continue(req, Map.put(state, :close_timer, timer))
  end

  defp announce_reconnect(req, state, after_ms) do
    frame = Protocol.encode({:reconnect, after_ms})
    Pending.handoff(state.pending)
    :ok = :cowboy_req.stream_body(frame, :nofin, req)
  end

  defp env_ms(key, default), do: Application.get_env(:controls_gateway, key, default)

  defp verdict(state) do
    if state.session.exp <= SignedCookie.now(),
      do: {:denied, :session_expired},
      else: check(state.kind, state.session, state.rpc)
  end

  defp offer(%{body: body, reply_to: reply}, req, state) do
    case Protocol.offer(body, state.accepts) do
      {:ok, alert} -> deliver(alert, reply, req, state)
      :other -> continue(req, state)
      :error -> invalid(req, state)
    end
  end

  defp deliver(alert, reply, req, state) do
    case Pending.track(state.pending, alert.ack) do
      :ok -> send_alert(alert, reply, req, state)
      {:error, _} -> down(req, state, :nats_down)
    end
  end

  defp send_alert(alert, reply, req, state) do
    Metrics.measure(:stream_write, fn ->
      frame = Protocol.encode({:alert, alert, state.user_id})
      :ok = :cowboy_req.stream_body(frame, :nofin, req)
    end)

    if Planes.publish(state.jetstream, reply, @accepted) != :ok,
      do: Metrics.count("Offer/ReplyFailed")

    Metrics.count("Stream/Delivered/#{label(state.kind)}")

    continue(req, state)
  end

  defp invalid(req, state) do
    Logger.warning("#{label(state.kind)} offer invalid")
    continue(req, state)
  end

  defp forward_state(body, req, state) do
    case Protocol.state(body, state.accepts) do
      {:ok, frame} ->
        :ok = :cowboy_req.stream_body(frame, :nofin, req)

      :other ->
        :ok

      :error ->
        Logger.warning("Overlay state invalid")
    end

    continue(req, state)
  end

  defp announce(req, %{revision: revision} = state, revision), do: continue(req, state)

  defp announce(req, state, revision) do
    frame = Protocol.encode({:revision, revision})
    :ok = :cowboy_req.stream_body(frame, :nofin, req)
    continue(req, %{state | revision: revision})
  end

  defp down_reason(ref, %{monitor: ref}), do: :nats_down
  defp down_reason(_ref, _state), do: :rpc_down

  defp schedule_check(state),
    do: schedule(state, env_ms(:overlay_check_ms, @check_ms))

  defp recheck_ms do
    ms = env_ms(:overlay_recheck_ms, @recheck_ms)
    Platform.Backoff.between_ms(ms - div(ms, 5), ms)
  end

  defp schedule(state, interval_ms) do
    remaining = max(0, state.session.exp * 1_000 - System.system_time(:millisecond))
    timer = :erlang.start_timer(min(interval_ms, remaining), self(), :check)
    Map.put(state, :check_timer, timer)
  end

  defp initial_frame(retry_ms), do: "retry: #{Enum.random(retry_ms)}\n" <> @ping_frame
  defp event_headers(headers), do: Map.put(headers, "content-type", "text/event-stream")
  defp continue(req, state), do: {:ok, req, state, :hibernate}

  defp label(kind), do: Map.fetch!(@labels, kind)

  defp stop(req, state, reason) do
    Metrics.count("Stream/Closed/#{reason}")
    log_stop(reason, state)
    :cowboy_req.stream_body("", :fin, req)
    {:stop, req, state}
  end

  defp log_stop(reason, state) when reason in [:drain, :revoked],
    do:
      Logger.info("#{label(state.kind)} events stream closed",
        reason: Platform.LogFormatter.reason(reason)
      )

  defp log_stop(reason, state),
    do:
      Logger.warning(
        "#{label(state.kind)} events stream closed",
        reason: Platform.LogFormatter.reason(reason)
      )
end
