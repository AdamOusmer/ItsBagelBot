# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat do
  alias ControlsGateway.Chat.Fanout

  def wanted?(%{
        "kind" => "system",
        "template" => "chatbox",
        "widget" => %{"kind" => "chatbox", "settings" => settings}
      })
      when is_map(settings), do: true

  def wanted?(_document), do: false

  def follow(%{kind: :overlay, chat: true} = state), do: watch(state)
  def follow(state), do: unwatch(state)

  defp watch(%{chat_watch: watch} = state) when is_reference(watch), do: state

  defp watch(state) do
    watch = Process.monitor(Fanout)
    Fanout.watch(Integer.to_string(state.user_id), watch)
    Map.put(state, :chat_watch, watch)
  end

  defp unwatch(%{chat_watch: watch} = state) when is_reference(watch) do
    Process.demonitor(watch, [:flush])
    Fanout.unwatch()
    %{state | chat_watch: nil}
  end

  defp unwatch(state), do: state

  def write({:chat, watch, frame}, req, %{chat_watch: watch}) do
    :ok = :cowboy_req.stream_body(frame, :nofin, req)
    Fanout.written(watch)
  end

  def write(_stale, _req, _state), do: :ok
end
