# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Settings do
  @moduledoc "A pet overlay's settings, with the defaults for every missing key."

  defstruct animal: "corgi",
            color: "own",
            name: "Bagel",
            clicks: true,
            bits: true,
            chat: true

  def from_document(%{
        "kind" => "system",
        "template" => "pet",
        "widget" => %{"kind" => "pet", "settings" => settings}
      })
      when is_map(settings) do
    fields =
      for {key, default} <- Map.from_struct(%__MODULE__{}) do
        {key, value(settings[Atom.to_string(key)], default)}
      end

    {:ok, struct!(__MODULE__, fields)}
  end

  def from_document(_document), do: :error

  defp value(nil, default), do: default
  defp value("", default), do: default
  defp value(value, _default), do: value
end
