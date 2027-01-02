# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ChatFork do
  alias Ingress.{BroadcasterCache, ChatPresence}
  alias Ingress.ChatFork.Publisher
  alias Platform.ChatContract

  @chat ChatContract.kind(:chat)
  @message_deleted ChatContract.kind(:message_deleted)
  @user_cleared ChatContract.kind(:user_cleared)
  @chat_cleared ChatContract.kind(:chat_cleared)

  @removals %{
    "channel.chat.message_delete" => @message_deleted,
    "channel.chat.clear_user_messages" => @user_cleared,
    "channel.chat.clear" => @chat_cleared
  }

  def removal_types, do: Map.keys(@removals)

  @spec chat(:premium | :standard, map(), map()) :: :ok
  def chat(
        tier,
        %{
          "message_id" => <<_, _::binary>>,
          "chatter_user_id" => <<_, _::binary>>,
          "message" => %{"text" => text}
        } = event,
        meta
      )
      when is_binary(text) do
    case watched_channel(event, meta) do
      nil ->
        :ok

      channel ->
        Publisher.publish(ChatContract.subject(tier, channel), chat_fact(channel, event, meta))
    end
  end

  def chat(_tier, _event, _meta), do: :ok

  @spec removal(String.t(), map(), map()) :: :ok
  def removal(type, event, meta) do
    case watched_channel(event, meta) do
      nil -> :ok
      channel -> admitted_removal(BroadcasterCache.lane(channel), {type, channel}, event, meta)
    end
  end

  defp admitted_removal(:drop, _target, _event, _meta), do: :ok

  defp admitted_removal(_lane, {type, channel}, event, meta) do
    fact = removal_fact(Map.fetch!(@removals, type), channel, event, meta)
    Publisher.publish(ChatContract.subject(:moderation, channel), fact)
  end

  defp watched_channel(_event, %{origin: :trial}), do: nil

  defp watched_channel(%{"broadcaster_user_id" => channel}, _meta),
    do: if(ChatPresence.demanded?(channel), do: channel)

  defp watched_channel(_event, _meta), do: nil

  defp fact(kind, channel, meta), do: ChatContract.fact(kind, channel, meta.msg_id, meta.ts)

  defp chat_fact(channel, %{"message" => message} = event, meta) do
    @chat
    |> fact(channel, meta)
    |> Map.merge(%{
      id: event["message_id"],
      user: %{
        id: event["chatter_user_id"],
        name: event["chatter_user_name"],
        login: event["chatter_user_login"],
        color: event["color"] || ""
      },
      badges: badge_sets(event["badges"]),
      message: %{text: message["text"], parts: parts(message)}
    })
    |> Map.merge(cheer(event))
  end

  defp cheer(%{"cheer" => %{"bits" => bits}}) when is_integer(bits), do: %{bits: bits}
  defp cheer(_event), do: %{}

  defp removal_fact(@message_deleted = kind, channel, event, meta),
    do: kind |> fact(channel, meta) |> Map.put(:id, event["message_id"])

  defp removal_fact(@user_cleared = kind, channel, event, meta),
    do: kind |> fact(channel, meta) |> Map.put(:user, %{id: event["target_user_id"]})

  defp removal_fact(@chat_cleared = kind, channel, _event, meta), do: fact(kind, channel, meta)

  defp badge_sets(badges) when is_list(badges),
    do: for(%{"set_id" => set} <- badges, is_binary(set), do: set)

  defp badge_sets(_badges), do: []

  defp parts(%{"fragments" => [_ | _] = fragments, "text" => text}) do
    parts = for %{"text" => value} = fragment <- fragments, is_binary(value), do: part(fragment)
    if parts == [], do: [%{t: "text", text: text}], else: parts
  end

  defp parts(%{"text" => text}), do: [%{t: "text", text: text}]

  defp part(%{"type" => "emote", "emote" => %{"id" => <<_, _::binary>> = id}, "text" => text}),
    do: %{t: "emote", id: id, text: text}

  defp part(fragment), do: %{t: "text", text: fragment["text"]}
end
