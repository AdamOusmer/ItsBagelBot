# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.ChatContract do
  @moduledoc "Chat fan-out wire contract: ingress publishes facts, the gateway leases channels."

  # Both services deploy separately: a changed version, subject or field must stay readable by the old peer.
  @version 1
  @lanes [:premium, :standard, :moderation]
  @kinds %{
    chat: "chat",
    message_deleted: "message_deleted",
    user_cleared: "user_cleared",
    chat_cleared: "chat_cleared"
  }
  @presence_prefix "chat.presence."

  def version, do: @version

  def lanes, do: @lanes

  def kind(name), do: Map.fetch!(@kinds, name)

  def subject(lane, channel) when lane in @lanes, do: "chat.#{lane}.#{channel}"

  def presence_subject(gateway), do: @presence_prefix <> gateway

  def presence_wildcard, do: presence_subject("*")

  @spec presence_gateway(String.t()) :: {:ok, String.t()} | :error
  def presence_gateway(@presence_prefix <> gateway) when gateway != "" do
    if String.contains?(gateway, "."), do: :error, else: {:ok, gateway}
  end

  def presence_gateway(_subject), do: :error

  def fact(kind, channel, event_id, at),
    do: %{v: @version, channel: channel, event_id: event_id, kind: kind, at: at}

  def lease(rev, channels), do: %{v: @version, rev: rev, channels: channels}

  @spec parse_lease(term()) :: {:ok, pos_integer(), list()} | :error
  def parse_lease(%{"v" => @version, "rev" => rev, "channels" => channels})
      when is_integer(rev) and rev > 0 and is_list(channels),
      do: {:ok, rev, channels}

  def parse_lease(_message), do: :error
end
