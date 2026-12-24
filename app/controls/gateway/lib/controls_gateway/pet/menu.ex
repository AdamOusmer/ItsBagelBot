# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Menu do
  @moduledoc "What viewers can do with a pet, and the card the Twitch extension draws from it."

  alias ControlsGateway.Powered.Page

  @path Path.expand("../../../../../../overlays/pet-menu.json", __DIR__)
  @external_resource @path
  @menu @path |> File.read!() |> Jason.decode!(keys: :atoms)
  @clicks Map.new([@menu.touch | @menu.acts], &{&1.id, &1})
  @richest_first Enum.sort_by(@menu.snacks, & &1.bits, :desc)
  @languages Map.new(@menu.touch.line, fn {language, _line} -> {"#{language}", language} end)
  @plain "bagel"

  def click(id), do: Map.fetch(@clicks, id)

  def price(sku) do
    case Enum.find(@richest_first, &(&1.id == sku)) do
      %{bits: bits} -> {:ok, bits}
      nil -> :error
    end
  end

  def reached(amount),
    do: Enum.find_value(@richest_first, @plain, &if(amount >= &1.bits, do: &1.id))

  def card(settings, language) do
    language = Map.get(@languages, language, :en)
    show = &entry(&1, settings.name, language)

    %{
      picture: picture("#{settings.animal}-#{settings.color}"),
      touch: show.(@menu.touch),
      acts: Enum.map(@menu.acts, show),
      snacks: Enum.map(@menu.snacks, show)
    }
  end

  defp entry(item, name, language) do
    for {key, value} <- Map.drop(item, [:act, :bits]),
        into: %{picture: picture("act-" <> item.id)} do
      {key, said(value, name, language)}
    end
  end

  defp said(%{} = words, name, language),
    do: words |> Map.fetch!(language) |> String.replace("{name}", name)

  defp said(value, _name, _language), do: value

  defp picture(name), do: "/powered/assets/pets/#{name}.webp?v=#{Page.version()}"
end
