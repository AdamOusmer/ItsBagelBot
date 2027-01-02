# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Trace do
  @moduledoc false

  alias Ingress.{Config, Metrics}

  # Wire contract with pkg/bus/ingress_trace.go; both sides change together.
  @header "bagel-ingress"
  @version "v1"
  @context_key {__MODULE__, :context}
  @message_id ~r/\A[0-9A-Za-z_.:+\/=-]{1,96}\z/

  def notification(enqueued_at, _payload, meta, fun) when is_function(fun, 0) do
    now = System.monotonic_time()

    wait_us = micros(max(now - enqueued_at, 0))
    Metrics.observe(:queue, wait_us)

    Process.put(@context_key, %{
      identity: nil,
      started: now,
      started_us: System.os_time(:microsecond),
      wait_us: wait_us,
      message_id: Map.get(meta, :msg_id),
      steps: []
    })

    try do
      fun.()
    after
      Process.delete(@context_key)
      Metrics.observe(:notification, micros(System.monotonic_time() - now))
    end
  end

  def trace_headers do
    case trace_context() do
      nil -> []
      context -> headers(context)
    end
  end

  def hold do
    case trace_context() do
      nil -> nil
      context -> Map.put(context, :held_at, System.monotonic_time())
    end
  end

  def held_headers(nil), do: []

  def held_headers(%{held_at: held_at, started: started} = context) do
    step = {"squash", micros(held_at - started), micros(System.monotonic_time() - held_at)}
    Metrics.observe(:squash, elem(step, 2))
    headers(%{context | steps: [step | context.steps]})
  end

  defp trace_context do
    case Process.get(@context_key) do
      %{identity: nil} = context ->
        context = %{
          context
          | identity: :crypto.strong_rand_bytes(24),
            message_id: message_id(context.message_id)
        }

        Process.put(@context_key, context)
        context

      context ->
        context
    end
  end

  defp headers(context) do
    <<trace::binary-size(32), span::binary>> = Base.encode16(context.identity, case: :lower)
    parent = "00-" <> trace <> "-" <> span <> "-01"
    [{"traceparent", parent}, {@header, header_value(context)}]
  end

  def headers_for(subject, headers) do
    if chat_lane?(subject), do: headers || trace_headers(), else: []
  end

  def span(name, fun) when is_function(fun, 0) do
    case Process.get(@context_key) do
      nil -> fun.()
      context -> record_step(name, context.started, fun)
    end
  end

  defp record_step(name, started, fun) do
    step_start = System.monotonic_time()

    try do
      fun.()
    after
      step = {name, micros(step_start - started), micros(System.monotonic_time() - step_start)}

      observe(name, elem(step, 2))

      with %{steps: steps} = context <- Process.get(@context_key) do
        Process.put(@context_key, %{context | steps: [step | steps]})
      end
    end
  end

  defp observe("route", us), do: Metrics.observe(:route, us)
  defp observe("broadcaster_status.request", us), do: Metrics.observe(:broadcaster_status, us)
  defp observe(_, _), do: :ok

  defp chat_lane?(subject) do
    lanes = Config.hot_path().lane_subjects
    subject == lanes.premium or subject == lanes.standard
  end

  defp header_value(context) do
    ended_us = context.started_us + micros(System.monotonic_time() - context.started)

    steps =
      context.steps
      |> Enum.reverse()
      |> Enum.map_join("|", fn {name, offset, duration} -> "#{name},#{offset},#{duration}" end)

    Enum.join(
      [@version, context.started_us, ended_us, context.wait_us, context.message_id, steps],
      ";"
    )
  end

  defp message_id(id) when is_binary(id) do
    if Regex.match?(@message_id, id), do: id, else: ""
  end

  defp message_id(_id), do: ""

  defp micros(native), do: System.convert_time_unit(native, :native, :microsecond)
end
