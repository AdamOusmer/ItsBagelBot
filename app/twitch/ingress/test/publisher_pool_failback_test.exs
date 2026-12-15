# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats.PublisherPoolFailbackTest do
  use ExUnit.Case, async: false

  alias Ingress.Nats.{Publisher, PublisherPool}
  alias Ingress.TestSupport.NatsServer
  import Ingress.EnvCase

  setup do
    on_exit(fn -> :persistent_term.erase({Ingress.Nats.Publisher, :n}) end)
  end

  test "a publisher starting before its broker delivers as soon as the broker recovers" do
    port = NatsServer.free_port()
    settings = [%{host: "127.0.0.1", port: port, no_responders: true}]
    put_env(nats_bus: settings, publish_connections: 1, publish_wire: :single)
    start_supervised!(PublisherPool)
    assert {:error, :not_connected} = Publisher.enqueue("test.publisher", "early")
    NatsServer.start(port)
    observer = :publisher_pool_observer
    start_supervised!(Platform.Nats.connection_child(observer, observer, settings))
    assert eventually(fn -> Platform.Nats.connected?(observer) end)
    {:ok, _} = Platform.Nats.subscribe(observer, self(), "test.publisher")
    assert eventually(fn -> Publisher.enqueue("test.publisher", "fresh") == :ok end, 150)
    assert_receive {:msg, %{body: "fresh", reply_to: inbox}}, 500
    :ok = Platform.Nats.publish(observer, inbox, ~s({"stream":"TEST","seq":1}))
    refute_receive {:msg, %{body: "early"}}
  end

  for {label, shards, names} <- [
        {"a single publisher shard stays in place", 1, [:gnat_bus]},
        {"every publisher shard is covered when the pool can spill", 3,
         [:gnat_bus, :gnat_bus_pub_0, :gnat_bus_pub_1, :gnat_bus_pub_2]}
      ] do
    test label do
      :persistent_term.put({Ingress.Nats.Publisher, :n}, unquote(shards))
      assert unquote(names) == Enum.map(PublisherPool.hub_failback_connections(), &elem(&1, 0))
    end
  end
end
