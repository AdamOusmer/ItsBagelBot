# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Retry do
  def delay_ns(attempt), do: min(attempt, 10) * 1_000_000_000
end
