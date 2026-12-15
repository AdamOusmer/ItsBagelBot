# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.StatusPlugTest do
  use ExUnit.Case, async: false
  import Plug.Test
  import Plug.Conn

  alias Ingress.StatusPlug

  defp call(path), do: StatusPlug.call(conn(:get, path), [])

  test "healthz is process liveness only" do
    conn = call("/healthz")
    assert conn.status == 200
  end

  test "unknown path is 404" do
    assert call("/nope").status == 404
  end

  test "readyz is 503 while the NATS planes are down" do
    assert call("/readyz").status == 503
  end

  test "status reports both planes as JSON" do
    conn = call("/status")
    assert conn.status == 503
    assert get_resp_header(conn, "content-type") |> hd() =~ "application/json"
    assert get_resp_header(conn, "cache-control") == ["no-store"]

    {:ok, body} = Platform.Sift.decode(conn.resp_body)
    assert body["service"] == "ingress"
    assert body["status"] == "down"
    assert Enum.map(body["checks"], & &1["name"]) == ["nats_rpc", "nats_bus", "subscriptions"]
    refute Enum.any?(body["checks"], & &1["ok"])
  end

  test "status is ok when both connection names are registered" do
    names = [:gnat, :gnat_bus]
    for name <- names, do: Process.register(spawn(fn -> Process.sleep(:infinity) end), name)
    on_exit(fn -> Enum.each(names, &release_name/1) end)

    assert call("/readyz").status == 503
    start_supervised!({Platform.Nats.SubscriptionRecovery, connections: names})

    conn = call("/status")
    assert conn.status == 200
    {:ok, body} = Platform.Sift.decode(conn.resp_body)
    assert body["status"] == "ok"
    assert Enum.all?(body["checks"], & &1["ok"])
    assert call("/readyz").status == 200
  end

  defp release_name(name) do
    case Process.whereis(name) do
      nil ->
        :ok

      pid ->
        Process.unregister(name)
        Process.exit(pid, :kill)
    end
  end
end
