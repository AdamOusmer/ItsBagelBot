# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
defmodule Ingress.VendorBoundaryTest do
  use ExUnit.Case, async: true

  test "service and test code reach vendor libraries only through shared packages" do
    config = Mix.Project.config()
    roots = ["config" | config[:elixirc_paths]] ++ Keyword.get(config, :test_paths, ["test"])

    files =
      roots
      |> Enum.flat_map(&Path.wildcard(Path.join(&1, "**/*.{ex,exs}")))
      |> Enum.uniq()

    assert files != []
    assert Platform.Boundary.violations(files) == []
  end
end
