# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.ChatContractTest do
  use ExUnit.Case, async: true

  alias Platform.ChatContract

  test "subjects keep their wire spelling" do
    assert Enum.map(ChatContract.lanes(), &ChatContract.subject(&1, "7")) ==
             ["chat.premium.7", "chat.standard.7", "chat.moderation.7"]

    assert ChatContract.presence_wildcard() == "chat.presence.*"
    assert ChatContract.presence_gateway("chat.presence.boot") == {:ok, "boot"}

    for subject <- ["chat.presence.", "chat.presence.a.b", "chat.premium.7"] do
      assert ChatContract.presence_gateway(subject) == :error
    end
  end

  test "a lease survives the round trip and other shapes are refused" do
    wire = %{"v" => 1, "rev" => 2, "channels" => ["7"]}
    assert ChatContract.lease(2, ["7"]) == %{v: 1, rev: 2, channels: ["7"]}
    assert ChatContract.parse_lease(wire) == {:ok, 2, ["7"]}

    for bad <- [%{wire | "v" => 2}, %{wire | "rev" => 0}, %{wire | "channels" => "7"}] do
      assert ChatContract.parse_lease(bad) == :error
    end
  end
end
