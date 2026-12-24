# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Http do
  @moduledoc "The extension API under /pet."

  require Logger

  alias ControlsGateway.{Http, Metrics, OverlayRequest}
  alias ControlsGateway.Overlay.Nats
  alias ControlsGateway.Pet.{Awake, Bits, Clicks, Extension, Menu, Settings, Waits}

  @headers %{
    "access-control-allow-headers" => "authorization, content-type",
    "access-control-allow-methods" => "GET, POST, OPTIONS",
    "access-control-allow-origin" => "*",
    "access-control-max-age" => "600",
    "cache-control" => "no-store",
    "referrer-policy" => "no-referrer",
    "x-content-type-options" => "nosniff"
  }
  @methods %{pet: "GET", act: "POST", bits: "POST"}
  @statuses %{token: 401, request: 400, off: 403, no_pet: 404, asleep: 409, unavailable: 503}
  @act_body 256
  @receipt_body 8_192

  def handle(%{method: "OPTIONS"} = conn, _route), do: Http.reply(conn, 204, @headers)

  def handle(%{method: method} = conn, route) do
    case Map.fetch!(@methods, route) do
      ^method -> authorized(conn, route)
      allowed -> Http.reply(conn, 405, Map.put(@headers, "allow", allowed <> ", OPTIONS"))
    end
  end

  defp authorized(conn, route) do
    with ["Bearer " <> token] <- Plug.Conn.get_req_header(conn, "authorization"),
         {:ok, viewer} <- Extension.viewer(token) do
      {result, conn} = run(route, conn, viewer)
      answer(result, conn)
    else
      {:error, _reason} = error -> answer(error, conn)
      _ -> answer({:error, :token}, conn)
    end
  end

  defp run(:pet, conn, viewer) do
    conn = Plug.Conn.fetch_query_params(conn)
    {show(viewer.channel, conn.query_params["language"]), conn}
  end

  defp run(:act, conn, viewer) do
    {body, conn} = json_body(conn, @act_body)
    {act(viewer, click(body)), conn}
  end

  defp run(:bits, conn, viewer) do
    {body, conn} = json_body(conn, @receipt_body)
    {throw_snack(viewer.channel, receipt(body)), conn}
  end

  defp json_body(conn, max) do
    if OverlayRequest.json?(conn),
      do: decode(OverlayRequest.read_body(conn, max)),
      else: {:error, conn}
  end

  defp decode({{:ok, body}, conn}), do: {Jason.decode(body), conn}
  defp decode({{:error, _reason}, conn}), do: {:error, conn}

  defp show(channel, language) do
    with {:ok, %{settings: settings}} <- find(channel) do
      {:ok,
       settings
       |> Map.take([:name, :clicks, :bits])
       |> Map.put(:awake, Awake.awake?(channel))
       |> Map.merge(Menu.card(settings, language))}
    end
  end

  defp click({:ok, %{"act" => id}}), do: Menu.click(id)
  defp click(_body), do: :error

  defp act(viewer, {:ok, click}) do
    with {:ok, pet} <- find(viewer.channel),
         :ok <- playable(pet),
         :ok <- Waits.claim(viewer.channel, viewer.viewer, click) do
      Clicks.add(viewer.channel, click.act)
      :accepted
    end
  end

  defp act(_viewer, :error), do: {:error, :request}

  defp receipt({:ok, %{"receipt" => token}}) do
    with {:ok, receipt} <- Extension.receipt(token),
         {:ok, bits} <- Menu.price(receipt.sku) do
      {:ok, Map.put(receipt, :bits, bits)}
    else
      :error -> {:error, :request}
      error -> error
    end
  end

  defp receipt(_body), do: {:error, :request}

  # A receipt means the Bits are already used: refusing it for a closed page or a switch loses them.
  defp throw_snack(channel, {:ok, receipt}) do
    with {:ok, pet} <- find(channel),
         :ok <- Bits.publish(pet, receipt) do
      :accepted
    end
  end

  defp throw_snack(_channel, error), do: error

  defp find(channel) do
    case Nats.resolve_owner(channel, "pet") do
      {:ok, overlay} ->
        pet(channel, overlay)

      {:not_found, _reason} ->
        {:error, :no_pet}

      {:unavailable, reason} ->
        Logger.warning("Pet lookup unavailable", reason: Platform.LogFormatter.reason(reason))
        {:error, :unavailable}
    end
  end

  defp pet(channel, overlay) do
    case Settings.from_document(overlay.document) do
      {:ok, settings} ->
        {:ok, %{channel: channel, settings: settings, premium: overlay.premium}}

      :error ->
        {:error, :no_pet}
    end
  end

  defp playable(%{settings: %{clicks: false}}), do: {:error, :off}

  defp playable(%{channel: channel}),
    do: if(Awake.awake?(channel), do: :ok, else: {:error, :asleep})

  defp answer(:accepted, conn), do: Http.reply(conn, 204, @headers)
  defp answer({:ok, body}, conn), do: Http.json(conn, 200, @headers, body)

  defp answer({:wait, seconds}, conn) do
    Metrics.count("Pet/Refused/wait")
    Http.json(conn, 429, @headers, %{wait: seconds})
  end

  defp answer({:error, reason}, conn) do
    Metrics.count("Pet/Refused/#{reason}")
    Http.json(conn, Map.fetch!(@statuses, reason), @headers, %{error: reason})
  end
end
