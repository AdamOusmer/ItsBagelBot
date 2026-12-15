# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.Nats.SubscriptionRecoveryTest do
  use ExUnit.Case, async: false
  alias Platform.Nats
  alias Platform.Nats.SubscriptionRecovery
  alias Platform.Nats.TestSupport.{NatsServer, Jetstream}

  @tag :tmp_dir
  test "a broker rejection removes readiness and rotates only its connection", %{tmp_dir: dir} do
    path = Path.join(dir, "broker.conf")

    File.write!(
      path,
      ~s(authorization { default_permissions { subscribe { deny: ["denied.>"] } }, users: [{user:"local", password:"test"}] })
    )

    port = NatsServer.start_configured(path)
    start_supervised!({SubscriptionRecovery, connections: [:recovering]})

    start_supervised!(
      Nats.connection_child(
        :recovering,
        :recovering,
        [%{host: "127.0.0.1", port: port, username: "local", password: "test"}],
        backoff_period: 100
      )
    )

    NatsServer.await_connection(:recovering)
    old = Process.whereis(:recovering)
    assert SubscriptionRecovery.ready?()

    assert {:ok, _} = Nats.subscribe(old, self(), "denied.example")

    assert Jetstream.eventually(fn -> not SubscriptionRecovery.ready?() end)
    assert Jetstream.eventually(fn -> not Process.alive?(old) end)
    NatsServer.await_connection(:recovering)
    assert SubscriptionRecovery.ready?()
    assert {:ok, _} = Nats.subscribe(:recovering, self(), "allowed")
    assert :ok = Nats.publish(:recovering, "allowed", "back")
    assert_receive {:msg, %{body: "back"}}, 1000
  end
end
