# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Squash do
  alias Ingress.{Config, Metrics, Pipeline, Trace}
  alias Ingress.Squash.Window

  @type base :: %{
          broadcaster_user_id: String.t(),
          broadcaster_user_login: String.t() | nil,
          lane: Config.chat_lane(),
          text: String.t(),
          emotes: [map()]
        }
  @type sender :: %{
          chatter_user_id: String.t() | nil,
          chatter_user_login: String.t() | nil,
          msg_id: String.t() | nil,
          ts: term(),
          badges: term()
        }

  def child_spec(opts), do: %{id: __MODULE__, start: {__MODULE__, :start_link, [opts]}}

  def start_link(opts \\ []) do
    GenServer.start_link(Window, opts, name: Keyword.get(opts, :name, __MODULE__))
  end

  @spec observe(base(), sender(), GenServer.server()) :: :first | :buffered
  def observe(base, sender, server \\ __MODULE__) do
    Window.observe(server, {:prepared, base, sender})
  end

  @spec observe_chat(Config.chat_lane(), map(), String.t(), map()) :: :first | :buffered
  def observe_chat(lane, event, text, meta) do
    Window.observe(__MODULE__, {:chat, lane, event, text, meta})
  end

  def cohort_key({:prepared, base, _sender}) do
    {base.broadcaster_user_id, base[:origin], base[:trial_generation], String.trim(base.text)}
  end

  def cohort_key({:chat, _lane, event, text, meta}) do
    {event["broadcaster_user_id"], Map.get(meta, :origin), Map.get(meta, :trial_generation),
     String.trim(text)}
  end

  def emit(%{base: base, senders: senders, count: count, trace: trace}, state) do
    distinct = senders |> MapSet.new(& &1.chatter_user_id) |> MapSet.size()
    ordered = Enum.reverse(senders)

    message = %{
      type: "channel.chat.message",
      lane: base.lane,
      broadcaster_user_id: base.broadcaster_user_id,
      broadcaster_user_login: base.broadcaster_user_login,
      origin: base[:origin],
      trial_generation: base[:trial_generation],
      text: base.text,
      msg_id: List.first(ordered).msg_id,
      senders: ordered,
      count: count,
      distinct_users: distinct
    }

    message =
      case base[:emotes] do
        [_ | _] = emotes -> Map.put(message, :emotes, emotes)
        _ -> message
      end

    Metrics.count("Cohorts/Emitted")
    Metrics.count("Cohorts/Senders", count)
    state.publish.(Config.hot_lane_subject(base.lane), message, Trace.held_headers(trace))
    true
  end

  def duplicate_parts({:prepared, base, sender}), do: {base, sender}

  def duplicate_parts({:chat, lane, event, text, meta}) do
    base = %{
      broadcaster_user_id: event["broadcaster_user_id"],
      broadcaster_user_login: event["broadcaster_user_login"],
      origin: if(Map.get(meta, :origin) == :trial, do: "trial"),
      trial_generation: Map.get(meta, :trial_generation),
      lane: lane,
      text: text,
      emotes: Pipeline.emote_spans(event)
    }

    sender = %{
      chatter_user_id: event["chatter_user_id"],
      chatter_user_login: event["chatter_user_login"],
      msg_id: meta.msg_id,
      ts: meta.ts,
      badges: event["badges"]
    }

    {base, sender}
  end
end
