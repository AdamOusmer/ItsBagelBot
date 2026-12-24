# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet do
  @moduledoc "Processes behind the stream pet: viewer waits, open pages and the click tally."

  alias ControlsGateway.Pet.{Awake, Clicks, Waits}

  def children, do: [Waits, Awake, Clicks]
end
