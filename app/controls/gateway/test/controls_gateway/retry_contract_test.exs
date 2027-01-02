# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.RetryContractTest do
  use ExUnit.Case, async: true

  alias ControlsGateway.Overlays.Retry

  test "retries back off in positive nanoseconds and eventually stop increasing" do
    delays = Enum.map([1, 2, 3, 10, 100, 1_000], &Retry.delay_ns/1)

    assert Enum.all?(delays, &(is_integer(&1) and &1 > 0))
    assert Enum.sort(delays) == delays
    assert Enum.at(delays, -2) == List.last(delays)
  end
end
