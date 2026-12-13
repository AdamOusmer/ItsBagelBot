# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule PlatformCowboy.MixProject do
  use Mix.Project
  def project, do: [app: :platform_cowboy, version: "0.1.0", elixir: "~> 1.17", deps: deps()]
  def application, do: [extra_applications: [:logger, :ssl]]

  defp deps do
    [
      {:plug_cowboy, "~> 2.7"},
      {:cowboy,
       git: "https://github.com/ninenines/cowboy.git",
       ref: "bfcf7aa1c12c0b1d0dc3ed1d3bfde73124fcee97",
       override: true},
      {:cowlib,
       git: "https://github.com/ninenines/cowlib.git",
       ref: "6df0a44b9d8d9f56ea6d5299f6764797b4a92edf",
       override: true},
      {:ranch,
       git: "https://github.com/ninenines/ranch.git",
       ref: "b39d299bcaf41a76369acae04adcee2d5c332ecf",
       override: true},
      {:websock_adapter, "~> 0.5"},
      {:platform_websocket, path: "../websocket", only: :test}
    ]
  end
end
