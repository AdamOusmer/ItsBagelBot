# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.PendingTest do
  use ExUnit.Case, async: false

  import ControlsGateway.TestSupport.Await

  alias ControlsGateway.Overlays.{Acks, Handle, Pending}
  alias Platform.Nats.Planes
  alias Platform.Nats.TestSupport.NatsServer

  @ack "$JS.ACK.OVERLAYS_STANDARD.overlays-standard.1.2.3.4.5"
  @other "$JS.ACK.OVERLAYS_STANDARD.overlays-standard.1.3.4.5.6"
  @sync "test.pending.sync"

  setup do
    put_env(:overlay_cookie_key, :crypto.strong_rand_bytes(32))
    %{jetstream: {host, port}} = NatsServer.start_planes(nil)

    remote =
      start_supervised!(%{
        id: :remote,
        start: {Gnat, :start_link, [%{host: host, port: port}]},
        restart: :temporary
      })

    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "$JS.ACK.>")

    owner =
      Task.async(fn ->
        receive do
          :close -> :ok
        end
      end)

    pending = Pending.start(owner.pid, 7, %Planes{plane: :jetstream, pid: remote})
    %{owner: owner, pending: pending, remote: remote}
  end

  test "a terminal HTTP ACK on another connection clears only that delivery", ctx do
    {:ok, before} = Gnat.active_subscriptions(ctx.remote)
    :ok = Pending.track(ctx.pending, @ack)
    :ok = Pending.track(ctx.pending, @other)
    assert Gnat.active_subscriptions(ctx.remote) == {:ok, before + 1}

    {:ok, sync_sid} = Gnat.sub(ctx.remote, self(), @sync)
    sync(ctx.remote, sync_sid, "subscribed")

    assert post(:ack, 7).status == 204
    assert_receive {:msg, %{topic: @ack, body: "+ACK"}}, 1_000
    sync(:gnat_jetstream, sync_sid, "settled")
    :ok = Gnat.unsub(ctx.remote, sync_sid)
    close(ctx)
    assert_receive {:msg, %{topic: @other, body: "-NAK"}}, 1_000
    refute_receive {:msg, %{topic: @ack, body: "-NAK"}}
    eventually(fn -> Gnat.active_subscriptions(ctx.remote) == {:ok, before} end)
  end

  test "progress and another user's ACK leave the delivery pending", ctx do
    :ok = Pending.track(ctx.pending, @ack)
    assert post(:progress, 7).status == 204
    assert_receive {:msg, %{topic: @ack, body: "+WPI"}}, 1_000
    assert post(:ack, 42).status == 204
    assert_receive {:msg, %{topic: @ack, body: "+ACK"}}, 1_000
    close(ctx)
    assert_receive {:msg, %{topic: @ack, body: "-NAK"}}, 1_000
  end

  test "failed attachment is visible before a client is given a handle", ctx do
    :ok = Gnat.stop(ctx.remote)
    assert {:error, :not_connected} = Pending.track(ctx.pending, @ack)
    close(ctx)
    refute_receive {:msg, %{topic: @ack}}
  end

  defp post(action, user_id) do
    handle = Handle.sign(user_id, @ack)
    json = if action == :ack, do: %{handle: handle}, else: %{handles: [handle]}

    conn =
      Plug.Test.conn(:post, "/o/#{action}", Jason.encode!(json))
      |> Plug.Conn.put_req_header("content-type", "application/json")

    case action do
      :ack -> Acks.ack(conn, %{user_id: user_id}, %{})
      :progress -> Acks.progress(conn, %{user_id: user_id}, %{})
    end
  end

  defp sync(conn, sid, marker) do
    :ok = Gnat.pub(conn, @sync, marker)
    assert_receive {:msg, %{sid: ^sid, body: ^marker}}, 1_000
  end

  defp close(ctx) do
    ref = Process.monitor(ctx.pending)
    send(ctx.owner.pid, :close)
    :ok = Task.await(ctx.owner)
    assert_receive {:DOWN, ^ref, :process, _pid, :normal}, 1_000
  end
end
