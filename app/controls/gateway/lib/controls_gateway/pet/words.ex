# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Words do
  @moduledoc "Turns one chat fact into the act a pet page shows, never carrying chat text."

  alias ControlsGateway.Metrics
  alias ControlsGateway.Pet.{Menu, Waits}

  @verbs %{"feed" => "bagel", "pet" => "pat", "boop" => "pat"}

  def act(%{"kind" => "chat", "bits" => bits, "user" => user}, _channel, %{bits: true})
      when is_integer(bits) and bits > 0 do
    counted(%{act: "snack", snack: Menu.reached(bits), by: user["name"], bits: bits})
  end

  def act(%{"kind" => "chat"} = fact, channel, %{chat: true} = settings) do
    with {:ok, click} <- parse(fact["message"]["text"], settings.name),
         :ok <- Waits.claim(channel, fact["user"]["id"], click) do
      counted(click.act)
    else
      _ -> :none
    end
  end

  def act(_fact, _channel, _settings), do: :none

  defp parse(text, name) do
    with [verb | rest] <- tokens(text),
         {:ok, id} <- Map.fetch(@verbs, verb),
         true <- addressed?(rest, [["bagel"], tokens(name)]) do
      Menu.click(id)
    else
      _ -> :none
    end
  end

  defp tokens(text), do: text |> String.downcase() |> String.split()

  defp addressed?(["the" | tail] = rest, targets), do: rest in targets or tail in targets
  defp addressed?(rest, targets), do: rest in targets

  defp counted(act) do
    Metrics.count("Pet/Act/#{act.act}")
    {:ok, act}
  end
end
