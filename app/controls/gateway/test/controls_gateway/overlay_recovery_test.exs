# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.OverlayRecoveryTest do
  use ExUnit.Case, async: false

  alias ControlsGateway.{SignedCookie, Subjects}
  alias ControlsGateway.Overlays.{Stream, Usage}
  alias Platform.Nats.TestSupport.NatsServer

  test "a missed impression can publish after reconnect and only then becomes deduplicated" do
    start_supervised!(Usage)
    overlay = %{overlay_id: 7, user_id: 12, usage: %{section: "system", kind: "powered"}}
    assert :ok = Usage.shown(overlay)

    NatsServer.start_planes(nil)
    {:ok, sid} = Gnat.sub(:gnat_jetstream, self(), Subjects.overlay_usage())
    Usage.shown(overlay)
    assert_receive {:msg, %{sid: ^sid, body: body}}, 2_000
    assert %{"event" => "shown", "user_id" => 12} = Jason.decode!(body)

    Usage.shown(overlay)
    refute_receive {:msg, %{sid: ^sid}}, 200
  end

  test "a burst of link invalidations replaces the periodic check with one earlier timer" do
    state = stream()
    changed = signal(state, :link_changed)
    assert Process.read_timer(state.check_timer) == false
    assert changed.check_timer != state.check_timer

    for _ <- 1..20, do: assert(signal(changed, :link_changed) == changed)
    assert signal(changed, {:timeout, state.check_timer, :check}) == changed
    Process.cancel_timer(changed.check_timer)
  end

  test "an unavailable projector leaves just one retry, even after an immediate recheck" do
    NatsServer.start_planes(nil)
    start_supervised!({Platform.Cache, name: :tts_check, ttl_ms: 30_000, capacity: 10})
    state = stream()
    first = signal(state, :check)
    assert Process.read_timer(state.check_timer) == false
    assert is_integer(Process.read_timer(first.check_timer))

    next = signal(first, :check)
    assert Process.read_timer(first.check_timer) == false
    assert signal(next, {:timeout, first.check_timer, :check}) == next
    assert is_integer(Process.cancel_timer(next.check_timer))
  end

  defp stream do
    %{
      kind: :tts,
      rpc: :rpc,
      session: %{exp: SignedCookie.now() + 600, generation: 1, user_id: 12},
      check_timer: :erlang.start_timer(60_000, self(), :check)
    }
  end

  defp signal(state, message) do
    {:ok, :request, next, :hibernate} = Stream.info(message, :request, state)
    next
  end
end
