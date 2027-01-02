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
       ref: "53853ad806477d49a55157fff870deffb011aa3e",
       override: true},
      {:cowlib,
       git: "https://github.com/ninenines/cowlib.git",
       ref: "c3c0ebbfa7cdff18f8bedcf2150bdb45d0c3d24d",
       override: true},
      {:ranch,
       git: "https://github.com/ninenines/ranch.git",
       ref: "c7fe1cc92b2d05cdba70edc6df2e5aa5f5c47634",
       override: true},
      {:websock_adapter, "~> 0.5"},
      {:platform_websocket, path: "../websocket", only: :test}
    ]
  end
end
