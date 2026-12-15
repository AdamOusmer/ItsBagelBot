# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats.PublisherTest do
  use Ingress.PublisherCase, async: false

  @idx_pending 1
  @idx_acked 3
  @idx_retried 4
  @idx_failed 5
  @idx_cohorts 6

  describe "id_from_topic/2" do
    @prefix "_INBOX.ingresspub.abc123."

    test "extracts the reply id under this collector's prefix" do
      assert Publisher.id_from_topic(@prefix <> "42", @prefix) == 42
    end

    test "ignores a subject outside the prefix" do
      assert Publisher.id_from_topic("twitch.ingress.event.premium", @prefix) == nil
    end

    test "ignores a non-integer or trailing-garbage suffix" do
      assert Publisher.id_from_topic(@prefix <> "nope", @prefix) == nil
      assert Publisher.id_from_topic(@prefix <> "4x", @prefix) == nil
      assert Publisher.id_from_topic(@prefix, @prefix) == nil
    end
  end

  describe "enqueue/2 admission" do
    setup do
      put_env(publish_max_pending: 2)

      start_publisher(:gnat_bus_pub_test)
    end

    test "refuses once the in-flight window is full and does not leak a slot", %{ctx: ctx} do
      :atomics.put(ctx.counter, @idx_pending, 2)

      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") ==
               {:error, :overloaded}

      assert :atomics.get(ctx.counter, @idx_pending) == 2
    end

    test "uses a constant-time hash set for pending publishes", %{ctx: ctx} do
      assert :ets.info(ctx.table, :type) == :set
    end

    test "drops to :not_connected when the shard's BUS connection is absent", %{ctx: ctx} do
      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") ==
               {:error, :not_connected}

      assert :atomics.get(ctx.counter, @idx_pending) == 0
    end

    test "flushes aggregate outcome counters instead of emitting per-event metrics", %{ctx: ctx} do
      :atomics.put(ctx.counter, @idx_acked, 12_000)
      :atomics.put(ctx.counter, @idx_retried, 7)
      :atomics.put(ctx.counter, @idx_failed, 2)

      send(Publisher.process_name(0), :gauge)
      _state = :sys.get_state(Publisher.process_name(0))

      assert :atomics.get(ctx.counter, @idx_acked) == 0
      assert :atomics.get(ctx.counter, @idx_retried) == 0
      assert :atomics.get(ctx.counter, @idx_failed) == 0
    end

    test "a saturated local shard falls through to spare publisher capacity", %{ctx: ctx} do
      conn = :gnat_bus_pub_fallback_test
      start_fake_gnat(conn, mode: :coalesce)

      start_supervised!(
        Supervisor.child_spec({Publisher, [index: 1, conn: conn]}, id: :fallback_publisher)
      )

      _ = :sys.get_state(Publisher.process_name(1))
      :persistent_term.put({Publisher, :n}, 2)

      :atomics.put(ctx.counter, @idx_pending, 2)

      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") == :ok
      assert_receive {:pub, "twitch.ingress.event.standard", "{}", _opts}, 500
      assert :atomics.get(ctx.counter, @idx_pending) == 2
    end
  end

  describe "zero batch wait" do
    setup do
      conn = :gnat_bus_pub_zero_wait_test
      put_env(publish_batch_size: 256, publish_batch_wait_ms: 0, publish_wire: :single)
      start_fake_gnat(conn, mode: :coalesce)
      start_publisher(conn)
    end

    test "queued enqueues share one cohort without a timer", %{ctx: ctx} do
      enqueue_burst([{"twitch.ingress.event.standard", 2}])

      assert_receive {:pub, _, ~s({"n":1}), _opts}, 500
      assert_receive {:pub, _, ~s({"n":2}), _opts}, 500
      assert :atomics.get(ctx.counter, @idx_cohorts) == 1
    end
  end

  describe "adaptive publish window" do
    setup do
      conn = :gnat_bus_adaptive_window_test
      put_env(publish_batch_size: 3, publish_batch_wait_ms: 5_000, publish_wire: :atomic)
      start_fake_gnat(conn)
      start_publisher(conn)
    end

    test "only a no-responder commit can replay a missing atomic batch", %{publisher: publisher} do
      subject = "twitch.ingress.event.standard"
      enqueue_burst([{subject, 3}])
      assert_receive {:pub, ^subject, first, start}, 500
      assert_receive {:pub, ^subject, middle, _}, 500
      assert_receive {:pub, ^subject, last, commit}, 500

      reject = fn opts ->
        send(
          publisher,
          {:msg, %{topic: Keyword.fetch!(opts, :reply_to), status: "503", body: ""}}
        )
      end

      reject.(start)
      refute_receive {:pub, _, _, _}, 150
      reject.(commit)

      for body <- [first, middle, last] do
        assert_receive {:pub, ^subject, actual, opts}, 500
        assert actual == body
        refute Map.has_key?(headers_map(opts), "nats-batch-id")
      end
    end

    test "an idle shard sends a singleton without waiting for the configured window" do
      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") == :ok
      assert_receive {:pub, _, "{}", opts}, 500
      refute Map.has_key?(headers_map(opts), "nats-batch-id")
    end

    test "steady arrivals share the window while a previous send awaits its ack", %{
      publisher: publisher
    } do
      subject = "twitch.ingress.event.standard"
      assert Publisher.enqueue(subject, "1") == :ok
      assert_receive {:pub, ^subject, "1", _}, 500
      assert Publisher.enqueue(subject, "2") == :ok
      {1, _, timer} = Map.fetch!(:sys.get_state(publisher).queues, subject)
      assert is_integer(Process.read_timer(timer))
      assert Publisher.enqueue(subject, "3") == :ok
      assert Publisher.enqueue(subject, "4") == :ok

      ids =
        for body <- ["2", "3", "4"] do
          assert_receive {:pub, ^subject, ^body, opts}, 500
          Map.fetch!(headers_map(opts), "nats-batch-id")
        end

      assert length(Enum.uniq(ids)) == 1
      assert eventually(fn -> Process.read_timer(timer) == false end)
    end

    test "a cold lane bypasses a busy lane's window without splitting its batch" do
      busy = "twitch.ingress.event.standard"
      cold = "twitch.ingress.event.premium"
      enqueue_burst([{busy, 2}, {cold, 1}])

      assert_receive {:pub, ^cold, _, opts}, 500
      refute Map.has_key?(headers_map(opts), "nats-batch-id")
      refute_received {:pub, ^busy, _, _}

      assert Publisher.enqueue(busy, ~s({"n":3})) == :ok

      batch_ids =
        for n <- 1..3 do
          body = ~s({"n":#{n}})
          assert_receive {:pub, ^busy, ^body, opts}, 500
          Map.fetch!(headers_map(opts), "nats-batch-id")
        end

      assert length(Enum.uniq(batch_ids)) == 1
    end
  end

  describe "official per-message PubAck cohorts" do
    setup do
      conn = :gnat_bus_pub_batch_test

      put_env(
        publish_batch_size: 2,
        publish_batch_wait_ms: 100,
        publish_wire: :single
      )

      start_fake_gnat(conn, mode: :coalesce)
      start_publisher(conn)
    end

    test "publish_acked hands the publisher one flat binary" do
      assert Ingress.Nats.publish_acked("twitch.ingress.event.standard", %{n: 1}) == :ok

      assert_receive {:pub, "twitch.ingress.event.standard", body, _opts}, 500
      assert is_binary(body)
      assert Platform.Sift.decode(body) == {:ok, %{"n" => 1}}
    end

    test "two concurrent events retain individual PubAcks without atomic headers", %{
      publisher: publisher
    } do
      one =
        Task.async(fn ->
          Publisher.enqueue("twitch.ingress.event.standard", ~s({"n":1}))
        end)

      two =
        Task.async(fn ->
          Publisher.enqueue("twitch.ingress.event.standard", ~s({"n":2}))
        end)

      assert Task.await(one) == :ok
      assert Task.await(two) == :ok

      assert_receive {:pub, _, _, first_opts}, 500
      assert_receive {:pub, _, _, second_opts}, 500

      opts = [first_opts, second_opts]
      headers = Enum.map(opts, &headers_map/1)

      Enum.each(headers, fn item ->
        refute Map.has_key?(item, "nats-msg-id")
        refute Map.has_key?(item, "nats-batch-id")
        refute Map.has_key?(item, "nats-batch-sequence")
        refute Map.has_key?(item, "nats-batch-commit")
        refute Map.has_key?(item, "nats-required-api-level")
      end)

      opts
      |> Enum.map(&Keyword.fetch!(&1, :reply_to))
      |> Enum.with_index(1)
      |> Enum.each(fn {reply, sequence} ->
        send(publisher, {
          :msg,
          %{topic: reply, body: ~s({"stream":"TWITCH_INGRESS","seq":#{sequence}})}
        })
      end)

      _state = :sys.get_state(publisher)
      ctx = :persistent_term.get({Publisher, :ctx, 0})
      assert :atomics.get(ctx.counter, @idx_pending) == 0
      assert :ets.info(ctx.table, :size) == 0
    end

    test "sampled trace headers survive the asynchronous publisher handoff", %{
      publisher: publisher
    } do
      traceparent = "00-050c91b77efca9b0ef38b30c182355ce-560ccffb087d1906-01"

      assert Publisher.enqueue(
               "twitch.ingress.event.standard",
               ~s({"n":1}),
               [{"traceparent", traceparent}]
             ) == :ok

      assert_receive {:pub, _, _, opts}, 500
      assert headers_map(opts)["traceparent"] == traceparent

      send(publisher, {
        :msg,
        %{
          topic: Keyword.fetch!(opts, :reply_to),
          body: ~s({"stream":"TWITCH_INGRESS","seq":1})
        }
      })

      _state = :sys.get_state(publisher)
    end
  end

  describe "the sweep never outruns replies already in its own mailbox" do
    setup do
      conn = :gnat_bus_pub_sweep_test
      put_env(publish_wire: :single, publish_batch_size: 1)

      start_fake_gnat(conn, mode: :coalesce)
      start_publisher(conn)
    end

    test "an explicit no-responder signal retries only the unresolved single", %{
      publisher: publisher,
      ctx: ctx
    } do
      assert :ok = Publisher.enqueue("twitch.ingress.event.standard", "{}")
      assert_receive {:pub, subject, "{}", opts}, 500
      original = Keyword.fetch!(opts, :reply_to)
      rejected = {:msg, %{topic: original, status: "503", body: ""}}
      send(publisher, rejected)
      send(publisher, rejected)
      assert_receive {:pub, ^subject, "{}", retry}, 500
      topic = Keyword.fetch!(retry, :reply_to)
      refute topic == original
      send(publisher, {:msg, %{topic: topic, body: ~s({"stream":"TWITCH_INGRESS","seq":1})}})
      refute_receive {:pub, _, _, _}, 150
      assert :atomics.get(ctx.counter, @idx_acked) == 1
      assert :atomics.get(ctx.counter, @idx_pending) == 0
    end

    test "empty replies without a no-responder status never replay", %{publisher: publisher} do
      assert :ok = Publisher.enqueue("twitch.ingress.event.standard", "{}")
      assert_receive {:pub, _, "{}", opts}, 500
      send(publisher, {:msg, %{topic: Keyword.fetch!(opts, :reply_to), body: ""}})
      refute_receive {:pub, _, _, _}, 150
    end

    test "a PubAck queued behind the tick resolves its row instead of expiring it", %{
      publisher: publisher,
      ctx: ctx
    } do
      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") == :ok
      assert_receive {:pub, _topic, _json, opts}, 500
      reply = Keyword.fetch!(opts, :reply_to)

      :sys.suspend(publisher)
      age_pending_rows(ctx)
      send(publisher, :sweep)
      send(publisher, {:msg, %{topic: reply, body: ~s({"stream":"TWITCH_INGRESS","seq":1})}})
      :sys.resume(publisher)
      _state = :sys.get_state(publisher)

      assert :atomics.get(ctx.counter, @idx_acked) == 1
      assert :atomics.get(ctx.counter, @idx_failed) == 0
      assert :atomics.get(ctx.counter, @idx_pending) == 0
      assert :ets.info(ctx.table, :size) == 0
    end
  end

  describe "failback/1" do
    setup do
      put_env(publish_batch_wait_ms: 60_000)
      conn = :gnat_bus_pub_failback_test
      gnat = start_fake_gnat(conn)
      Process.monitor(gnat)
      Map.put(start_publisher(conn), :gnat, gnat)
    end

    test "stops admitting, waits for every admitted entry, then drops the connection", %{
      ctx: ctx,
      gnat: gnat
    } do
      :atomics.put(ctx.counter, @idx_pending, 1)

      Publisher.failback(0)

      assert eventually(fn -> :persistent_term.get({Publisher, :ctx, 0}).draining end)
      assert Publisher.enqueue("twitch.ingress.event.standard", "{}") == {:error, :not_connected}
      assert :atomics.get(ctx.counter, @idx_pending) == 1
      refute_receive {:DOWN, _, :process, ^gnat, _}, 300

      :atomics.put(ctx.counter, @idx_pending, 0)

      assert_receive {:DOWN, _, :process, ^gnat, _}, 500
      assert eventually(fn -> not :persistent_term.get({Publisher, :ctx, 0}).draining end)
    end

    test "flushes entries still queued for a batch before it drops the connection", %{gnat: gnat} do
      enqueue_burst([{"twitch.ingress.event.standard", 2}])

      Publisher.failback(0)

      for _ <- 1..2, do: assert_receive({:pub, "twitch.ingress.event.standard", _, _}, 500)
      refute_receive {:DOWN, _, :process, ^gnat, _}, 200
    end
  end

  describe "failback/1 that cannot drain" do
    setup do
      put_env(publish_ack_timeout_ms: 50, publish_batch_hold_ms: 50, publish_attempts: 1)
      conn = :gnat_bus_pub_failback_stuck_test
      gnat = start_fake_gnat(conn)
      Process.monitor(gnat)
      Map.put(start_publisher(conn), :gnat, gnat)
    end

    test "gives up after its budget and keeps the connection", %{ctx: ctx, gnat: gnat} do
      :atomics.put(ctx.counter, @idx_pending, 1)

      Publisher.failback(0)

      assert eventually(fn -> :persistent_term.get({Publisher, :ctx, 0}).draining end)
      assert eventually(fn -> not :persistent_term.get({Publisher, :ctx, 0}).draining end, 50)
      refute_receive {:DOWN, _, :process, ^gnat, _}, 100
    end
  end

  describe "connection monitors" do
    test "a replacement connection must subscribe before admitting new entries" do
      conn = :gnat_bus_pub_replacement_test
      start_fake_gnat(conn)
      %{publisher: publisher, ctx: ctx} = start_publisher(conn)
      :sys.suspend(publisher)

      try do
        stop_supervised!(FakeGnat)
        start_fake_gnat(conn)

        assert Publisher.enqueue("twitch.ingress.event.standard", "{}") ==
                 {:error, :not_connected}

        assert :atomics.get(ctx.counter, @idx_pending) == 0
      after
        :sys.resume(publisher)
      end

      assert eventually(fn -> Publisher.enqueue("twitch.ingress.event.standard", "{}") == :ok end)
      assert_receive {:pub, _topic, "{}", opts}, 500
      reply = Keyword.fetch!(opts, :reply_to)
      send(publisher, {:msg, %{topic: reply, body: ~s({"stream":"TWITCH_INGRESS","seq":1})}})
      _ = :sys.get_state(publisher)
      assert :atomics.get(ctx.counter, @idx_acked) == 1
      assert :atomics.get(ctx.counter, @idx_pending) == 0
    end

    test "the monitor is taken only by the path that stores it" do
      conn = :gnat_bus_pub_monitor_test
      silent = spawn(fn -> Process.sleep(:infinity) end)
      Process.register(silent, conn)
      on_exit(fn -> Process.exit(silent, :kill) end)

      start_supervised!({Publisher, [index: 0, conn: conn]})
      :persistent_term.put({Publisher, :n}, 1)
      on_exit(fn -> :persistent_term.erase({Publisher, :n}) end)

      publisher = Process.whereis(Publisher.process_name(0))
      Process.sleep(100)

      assert Process.info(publisher, :monitors) == {:monitors, [process: silent]}
    end
  end
end
