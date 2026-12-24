# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

Code.require_file("../../../pkg/elixir/policy/paths.exs", __DIR__)

defmodule ControlsGateway.MixProject do
  use Mix.Project

  @policies ~w(viewer.ex retry.ex)

  def project do
    [
      app: :controls_gateway,
      version: "0.1.0",
      elixir: "~> 1.17",
      start_permanent: Mix.env() == :prod,
      deps: deps(),
      releases: releases()
    ] ++ Platform.PolicyPaths.project("controls/gateway", @policies, elixirc_paths(Mix.env()))
  end

  def application do
    [
      extra_applications: [:logger, :crypto, :ssl],
      mod: {ControlsGateway.Application, []}
    ]
  end

  defp elixirc_paths(:test),
    do: ["lib", "test/support", Path.expand("../../../pkg/elixir/nats/test/support", __DIR__)]

  defp elixirc_paths(_env), do: ["lib"]

  defp deps do
    [
      {:jason, "~> 1.4"},
      {:mint_web_socket, "~> 1.0", only: :test, runtime: false},
      {:platform_cache, path: "../../../pkg/elixir/cache"},
      {:platform_chat_contract, path: "../../../pkg/elixir/chat_contract"},
      {:platform_cowboy, path: "../../../pkg/elixir/cowboy"},
      {:platform_nats, path: "../../../pkg/elixir/nats"},
      {:platform_new_relic, path: "../../../pkg/elixir/new_relic"},
      {:platform_startup, path: "../../../pkg/elixir/startup"}
    ]
  end

  defp releases do
    [
      controls_gateway: [
        include_executables_for: [:unix],
        strip_beams: true
      ]
    ]
  end
end
