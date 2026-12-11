# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Presence do
  @moduledoc "Announces an open visual overlay stream until its process ends."

  alias ControlsGateway.{Metrics, Subjects}
  alias Platform.Nats.Planes

  @alive_ms 30_000

  def start(owner, user_id, template) do
    page = %{
      user_id: user_id,
      template: template,
      session: Base.url_encode64(:crypto.strong_rand_bytes(12), padding: false)
    }

    spawn(fn ->
      ref = Process.monitor(owner)
      announce(page, "open")
      loop(ref, page)
    end)
  end

  defp loop(ref, page) do
    receive do
      {:DOWN, ^ref, :process, _pid, _reason} -> announce(page, "closed")
    after
      alive_ms() ->
        announce(page, "alive")
        loop(ref, page)
    end
  end

  defp alive_ms, do: Application.get_env(:controls_gateway, :overlay_presence_ms, @alive_ms)

  defp announce(page, state) do
    body = Jason.encode!(%{template: page.template, session: page.session, state: state})

    case Planes.connection(:jetstream) do
      %Planes{} = hub ->
        Planes.publish(hub, Subjects.overlay_presence(page.user_id), body)
        Metrics.count("Presence/#{state}")

      nil ->
        Metrics.count("Presence/NotConnected")
    end
  end
end
