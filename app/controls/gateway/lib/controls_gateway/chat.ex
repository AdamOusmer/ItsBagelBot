# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat do
  alias ControlsGateway.Chat.Fanout
  alias ControlsGateway.Pet.Settings

  def wanted?(%{
        "kind" => "system",
        "template" => "chatbox",
        "widget" => %{"kind" => "chatbox", "settings" => settings}
      })
      when is_map(settings), do: true

  def wanted?(_document), do: false

  @doc "What a page takes from the channel's chat: nothing, the facts, or pet acts."
  def view(document) do
    if wanted?(document), do: :chat, else: pet_view(Settings.from_document(document))
  end

  defp pet_view({:ok, %{chat: false, bits: false}}), do: nil
  defp pet_view({:ok, settings}), do: {:pet, settings}
  defp pet_view(:error), do: nil

  def follow(%{kind: :overlay, chat: nil} = state), do: unwatch(state)
  def follow(%{kind: :overlay, chat: view} = state), do: watch(state, view)
  def follow(state), do: unwatch(state)

  defp watch(%{chat_watch: watch, chat_view: view} = state, view) when is_reference(watch),
    do: state

  defp watch(%{chat_watch: watch} = state, view) when is_reference(watch) do
    Fanout.view(view)
    %{state | chat_view: view}
  end

  defp watch(state, view) do
    watch = Process.monitor(Fanout)
    Fanout.watch(Integer.to_string(state.user_id), watch, view)
    Map.merge(state, %{chat_watch: watch, chat_view: view})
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
