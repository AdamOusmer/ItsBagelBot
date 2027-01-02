# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ChatPresenceRecoveryTest do
  use ExUnit.Case, async: false

  alias Ingress.{ChatPresence, Health}
  alias Ingress.TestSupport.NatsServer
  alias Platform.Nats
  import Ingress.EnvCase

  @tag :tmp_dir
  test "chat presence resumes after a late subscription grant", %{tmp_dir: dir} do
    path = Path.join(dir, "broker.conf")
    pid = Path.join(dir, "broker.pid")
    configure(path, ~s(default_permissions { subscribe { deny: ["chat.presence.>"] } },))
    port = NatsServer.start(NatsServer.free_port(), ["-c", path, "-P", pid])
    start_connections(port)
    original = Nats.connection_pid(:gnat_bus)
    assert Health.up?(Health.report())

    start_supervised!(ChatPresence)

    start_supervised!(
      Nats.consumer_child(:presence, :gnat_bus, ChatPresence.Feed, [
        %{topic: ChatPresence.subject()}
      ])
    )

    assert eventually(fn -> not Health.up?(Health.report()) end)
    configure(path, "")
    {_, 0} = System.cmd("nats-server", ["-sl", "reload=" <> String.trim(File.read!(pid))])

    assert eventually(fn -> not Process.alive?(original) end, 300)
    assert eventually(&lease_received?/0, 600)
    assert Health.up?(Health.report())
  end

  defp configure(path, rules) do
    File.write!(path, ~s(authorization { #{rules} users: [{user:"local", password:"test"}] }))
  end

  defp start_connections(port) do
    names = [:gnat, :gnat_bus]
    settings = [%{host: "127.0.0.1", port: port, username: "local", password: "test"}]
    start_supervised!({Nats.SubscriptionRecovery, connections: names})

    for name <- names do
      start_supervised!(Nats.connection_child(name, name, settings, backoff_period: 100))
    end

    assert eventually(fn -> Enum.all?(names, &Nats.connected?/1) end)
  end

  defp lease_received? do
    Nats.publish(:gnat, "chat.presence.gateway", ~s({"v":1,"rev":1,"channels":["123"]}))
    ChatPresence.demanded?("123")
  end
end
