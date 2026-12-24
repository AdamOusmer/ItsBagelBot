# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats.Connections do
  def rpc, do: :gnat

  def bus, do: :gnat_bus
end
