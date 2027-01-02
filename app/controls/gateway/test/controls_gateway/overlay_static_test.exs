# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.OverlayStaticTest do
  use ControlsGateway.IntegrationCase, async: false

  alias ControlsGateway.TestSupport.HttpClient

  test "the browser source only loads the supported system kinds", %{http_port: port} do
    assert %{status: 200, body: body} = HttpClient.request(port, "GET", "/o")

    kinds =
      Regex.scan(~r{/powered/kinds/([^/]+)/}, body)
      |> Enum.map(&List.last/1)
      |> Enum.uniq()
      |> Enum.sort()

    assert kinds == ~w(chatbox mcsr pet powered songs)
    refute body =~ "overlay-runtime"

    for path <- ["/o/runtime/runtime.js", "/sandbox/widget-1"] do
      assert %{status: 404} = HttpClient.request(port, "GET", path)
    end
  end
end
