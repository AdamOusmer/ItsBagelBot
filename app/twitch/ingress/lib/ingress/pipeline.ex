# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Pipeline do
  alias Ingress.{BroadcasterCache, ChatFork, Config, Metrics, Nats, Squash, Trace}

  @type decision :: :special | :command | :chat

  @stream_types ["stream.online", "stream.offline"]
  @removal_types ChatFork.removal_types()

  def handle_event(payload, meta) do
    decision = Trace.span("route", fn -> route(payload, meta) end)

    case decision do
      {:publish, subject, message} ->
        publish_one(subject, message)

      {:publish_many, publishes} ->
        Enum.each(publishes, fn {subject, message} -> publish_one(subject, message) end)

      :fork ->
        :fork

      :squash ->
        Metrics.count("Squashed")
        :squash

      :oversized ->
        Metrics.count("Oversized")
        :oversized

      :drop ->
        Metrics.count("Dropped")
        :drop
    end
  end

  defp publish_one(subject, message) do
    Metrics.count(published_metric(message.lane))
    Nats.publish_acked(subject, message)
  end

  defp published_metric(:premium), do: "Published/premium"
  defp published_metric(:standard), do: "Published/standard"
  defp published_metric(:stream), do: "Published/stream"

  @spec notification_payload(binary() | map()) :: map()
  def notification_payload(frame) when is_binary(frame) do
    case Platform.Sift.decode(frame) do
      {:ok, %{"payload" => %{} = payload}} -> payload
      _ -> %{}
    end
  end

  def notification_payload(%{} = payload), do: payload
  def notification_payload(_), do: %{}

  @spec route(map(), map()) ::
          {:publish, String.t(), map()}
          | {:publish_many, [{String.t(), map()}]}
          | :fork
          | :squash
          | :oversized
          | :drop
  def route(%{"subscription" => %{"type" => type}, "event" => %{} = event}, meta)
      when is_binary(type) and type != "",
      do: do_route(type, event, meta, Config.hot_path())

  def route(_payload, _meta), do: :drop

  defp do_route(type, event, meta, hot) when type in @stream_types do
    body = event_body(type, event, meta)

    publishes =
      [{hot.lane_subjects.stream, Map.put(body, :lane, :stream)}] ++
        case event_lane(event) do
          :drop -> []
          lane -> [{Map.fetch!(hot.lane_subjects, lane), Map.put(body, :lane, lane)}]
        end

    {:publish_many, publishes}
  end

  defp do_route("channel.chat.message", event, meta, hot) do
    case chat_text(event) do
      nil -> :drop
      text when byte_size(text) > hot.max_chat_text_bytes -> :oversized
      text -> admitted_chat(event, %{text: text, meta: meta, hot: hot})
    end
  end

  defp do_route(type, event, meta, _hot) when type in @removal_types do
    ChatFork.removal(type, event, meta)
    :fork
  end

  defp do_route(type, event, meta, hot) do
    case event_lane(event) do
      :drop ->
        :drop

      lane ->
        body = type |> event_body(event, meta) |> Map.put(:lane, lane)
        {:publish, Map.fetch!(hot.lane_subjects, lane), body}
    end
  end

  defp chat_text(%{
         "broadcaster_user_id" => <<_, _::binary>>,
         "chatter_user_id" => <<_, _::binary>>,
         "message" => %{"text" => text}
       })
       when is_binary(text),
       do: text

  defp chat_text(_event), do: nil

  @spec decide(String.t(), String.t() | nil, Enumerable.t()) :: decision()
  def decide(text, chatter_id, special_user_ids) do
    cond do
      chatter_id != nil and chatter_id in special_user_ids -> :special
      String.starts_with?(String.trim_leading(text), "!") -> :command
      true -> :chat
    end
  end

  defp event_lane(event) do
    case broadcaster_id(event) do
      nil -> :standard
      id -> BroadcasterCache.lane(id)
    end
  end

  @spec broadcaster_id(map()) :: String.t() | nil
  def broadcaster_id(event) do
    event["broadcaster_user_id"] || event["to_broadcaster_user_id"]
  end

  defp event_body(type, event, meta) do
    %{
      type: type,
      event: event,
      shard_id: meta.shard_id,
      msg_id: meta.msg_id,
      received_at: meta.ts
    }
  end

  defp admitted_chat(event, chat) do
    case BroadcasterCache.lane(event["broadcaster_user_id"]) do
      :drop ->
        :drop

      lane ->
        ChatFork.chat(lane, event, chat.meta)
        decision = decide(chat.text, event["chatter_user_id"], chat.hot.special_user_ids)
        bot_chat(decision, lane, event, chat)
    end
  end

  defp bot_chat(:special, _lane, event, chat), do: chat_message(:premium, event, chat)
  defp bot_chat(:command, lane, event, chat), do: chat_message(lane, event, chat)

  defp bot_chat(:chat, lane, event, chat) do
    case Squash.observe_chat(lane, event, chat.text, chat.meta) do
      :buffered -> :squash
      :first -> chat_message(lane, event, chat)
    end
  end

  defp chat_message(lane, event, %{text: text, meta: meta, hot: hot}) do
    subject = Map.fetch!(hot.lane_subjects, lane)

    message = %{
      type: "channel.chat.message",
      lane: lane,
      broadcaster_user_id: event["broadcaster_user_id"],
      broadcaster_user_login: event["broadcaster_user_login"],
      broadcaster_user_name: event["broadcaster_user_name"],
      chatter_user_id: event["chatter_user_id"],
      chatter_user_login: event["chatter_user_login"],
      chatter_user_name: event["chatter_user_name"],
      text: text,
      badges: event["badges"],
      msg_id: meta.msg_id,
      event_id: meta.msg_id,
      chat_message_id: event["message_id"],
      shard_id: meta.shard_id,
      ts: meta.ts,
      received_at: meta.ts
    }

    message =
      case Map.get(meta, :origin) do
        :trial ->
          message
          |> Map.put(:origin, "trial")
          |> Map.put(:trial_generation, Map.fetch!(meta, :trial_generation))

        _ ->
          message
      end

    message = put_unless_empty(message, :emotes, emote_spans(event))
    {:publish, subject, put_unless_empty(message, :mentions, mentions(event))}
  end

  @doc """
  The AutoMod trial lane's `chat_input`: one record per admitted message, before
  squash folds it, so room statistics see every sender.
  """
  @spec trial_chat_input(map(), map(), DateTime.t()) :: map() | nil
  def trial_chat_input(
        %{"subscription" => %{"type" => "channel.chat.message"}, "event" => event},
        meta,
        ingested_at
      ) do
    hot = Config.hot_path()

    with text when is_binary(text) <- chat_text(event),
         true <- text != "" and byte_size(text) <= hot.max_chat_text_bytes do
      {:publish, _subject, message} =
        chat_message(:standard, event, %{text: text, meta: meta, hot: hot})

      %{
        kind: "chat_input",
        schema_version: 1,
        routing_version: 2,
        partition: room_partition(event["broadcaster_user_id"]),
        ingested_at: not_before_source(ingested_at, meta.ts),
        envelope: message |> Map.drop([:ts, :shard_id]) |> first_message(event)
      }
    else
      _ -> nil
    end
  end

  def trial_chat_input(_payload, _meta, _ingested_at), do: nil

  # The source stamps Twitch's clock; AutoMod rejects a record ingested before it.
  defp not_before_source(ingested_at, source_ts) do
    with {:ok, source, _offset} <- DateTime.from_iso8601(source_ts),
         :lt <- DateTime.compare(ingested_at, source) do
      DateTime.add(source, 1, :second)
    else
      _ -> ingested_at
    end
  end

  defp first_message(message, %{"message_type" => "user_intro"}),
    do: Map.put(message, :first_message, true)

  defp first_message(message, _event), do: message

  defp room_partition(id),
    do: :crypto.hash(:sha256, id) |> binary_part(0, 8) |> :binary.decode_unsigned() |> rem(128)

  defp put_unless_empty(message, _key, []), do: message
  defp put_unless_empty(message, key, value), do: Map.put(message, key, value)

  @spec mentions(map()) :: [%{user_id: String.t(), user_login: String.t(), user_name: String.t()}]
  def mentions(%{"message" => %{"fragments" => fragments}}) when is_list(fragments) do
    for %{"type" => "mention", "mention" => %{"user_id" => id} = mention} <- fragments,
        is_binary(id) do
      %{user_id: id, user_login: mention["user_login"], user_name: mention["user_name"]}
    end
  end

  def mentions(_event), do: []

  @emote_fragment_types ["emote", "cheermote"]

  @spec emote_spans(map()) :: [
          %{id: String.t() | nil, begin: non_neg_integer(), end: non_neg_integer()}
        ]
  def emote_spans(%{"message" => %{"fragments" => fragments}}) when is_list(fragments) do
    if Enum.any?(fragments, &(is_map(&1) and &1["type"] in @emote_fragment_types)),
      do: spans(fragments),
      else: []
  end

  def emote_spans(_event), do: []

  defp spans(fragments), do: spans(fragments, 0, [])

  defp spans([], _offset, acc), do: Enum.reverse(acc)

  defp spans([%{"text" => text} = fragment | rest], offset, acc) when is_binary(text) do
    next = offset + codepoint_width(text, 0)

    if fragment["type"] in @emote_fragment_types do
      span = %{id: fragment_id(fragment), begin: offset, end: next}
      spans(rest, next, [span | acc])
    else
      spans(rest, next, acc)
    end
  end

  defp spans(_invalid, _offset, _acc), do: []

  defp codepoint_width(<<c, rest::binary>>, n) when c < 0x80 or c >= 0xC0,
    do: codepoint_width(rest, n + 1)

  defp codepoint_width(<<_continuation, rest::binary>>, n), do: codepoint_width(rest, n)
  defp codepoint_width(<<>>, n), do: n

  defp fragment_id(%{"emote" => %{"id" => id}}) when is_binary(id), do: id
  defp fragment_id(%{"cheermote" => %{"prefix" => prefix}}) when is_binary(prefix), do: prefix
  defp fragment_id(_fragment), do: nil
end
