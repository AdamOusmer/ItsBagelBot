# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.PolicyPaths do
  def project(service, files, paths) do
    case System.fetch_env("BAGEL_POLICY_ROOT") do
      :error ->
        [elixirc_paths: paths ++ ["policy/lib"]]

      {:ok, root} ->
        unless Path.type(root) == :absolute do
          Mix.raise("BAGEL_POLICY_ROOT must be an absolute path")
        end

        lib = Path.join([root, service, "lib"])

        for file <- files, path = Path.join(lib, file), not File.regular?(path) do
          Mix.raise("Missing policy source: #{path}")
        end

        [
          elixirc_paths: paths ++ [lib],
          test_paths: ["test", Path.join([root, service, "test"])],
          build_path: "_build/policy"
        ]
    end
  end
end
