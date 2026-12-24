# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.ProtocolTest do
  use ExUnit.Case, async: true
  alias ControlsGateway.Overlays.Protocol
  alias ControlsGateway.Overlays.Protocol.Alert

  @contract File.read!("../../../overlays/protocol.json") |> Jason.decode!()
  @offer %{
    kind: "songqueue",
    ack: "$JS.ACK.OVERLAYS_STANDARD.overlays-standard.1.2.3.4.5",
    data: %{event_id: "abc"}
  }

  test "the session negotiates the shared protocol and sends observable heartbeats" do
    frames = [{:ready, %{kind: :tts, user_id: 7}}, :heartbeat, {:revision, 1}, {:reconnect, 100}]
    encoded = Enum.map(frames, &decode(Protocol.encode(&1)))
    assert Enum.map(encoded, &elem(&1, 0)) == @contract["session"]

    [{"ready", hello}, {"heartbeat", beat}, {"revision", 1}, {"reconnect", %{"after_ms" => 100}}] =
      encoded

    assert hello["protocol"] == @contract["version"]
    assert hello["heartbeat_ms"] == @contract["heartbeat_ms"]
    assert beat >= hello["now"]
  end

  test "song alerts retain event identities and invalid ack subjects are rejected" do
    assert {:ok, %Alert{event_id: "abc"}} = Protocol.offer(Jason.encode!(@offer), "songqueue")
    assert :error = Protocol.offer(Jason.encode!(%{@offer | ack: "invalid"}), "songqueue")
    assert :other = Protocol.offer(Jason.encode!(@offer), "tts")
  end

  test "state subjects cannot inject session or delivery frames" do
    for name <- @contract["feed"] -- ["chat"] do
      assert {:ok, frame} =
               Protocol.state(
                 Jason.encode!(%{type: name, data: %{}}),
                 if(name == "songs", do: "songqueue", else: name)
               )

      assert {^name, %{}} = decode(frame)
    end

    for name <-
          @contract["session"] ++
            @contract["support"] ++ @contract["delivery"] ++ ["snapshot", "chat", "unknown"] do
      assert :error = Protocol.state(Jason.encode!(%{type: name, data: %{}}), "songqueue")
    end

    assert :error = Protocol.state(~s({"type":"stats","data":false}), "songqueue")
  end

  test "templates and the revocation subject follow the shared contract" do
    for {template, frame} <- @contract["templates"] do
      assert Protocol.template?(template)
      assert Protocol.state_frame(template) == frame
    end

    refute Protocol.template?("chatbox")

    assert ControlsGateway.Subjects.tts_revoked(7) == @contract["tts_revoked_prefix"] <> "7"
  end

  defp decode(frame) do
    ["event: " <> name, "data: " <> json, "", ""] = String.split(IO.iodata_to_binary(frame), "\n")
    {name, Jason.decode!(json)}
  end
end
