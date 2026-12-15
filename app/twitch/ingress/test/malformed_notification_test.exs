# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.MalformedNotificationTest do
  use ExUnit.Case, async: true

  alias Ingress.Pipeline

  test "malformed notification frames drop before admission" do
    for frame <- ["{", "[]", "null", ~s({"payload":42}), ~s({"payload":[]})] do
      assert :drop = Pipeline.route(Pipeline.notification_payload(frame), %{})
    end
  end

  test "non-object events drop before dispatch" do
    for type <- ["stream.online", "channel.follow", "channel.chat.message"],
        event <- [nil, 1, [], "bad"] do
      payload = %{"subscription" => %{"type" => type}, "event" => event}
      assert :drop = Pipeline.route(payload, %{})
    end
  end
end
