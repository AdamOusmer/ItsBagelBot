# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.LogFormatterTest do
  use ExUnit.Case, async: false

  alias Platform.LogFormatter

  setup do
    previous = System.get_env("NEW_RELIC_APP_NAME")

    on_exit(fn ->
      if previous,
        do: System.put_env("NEW_RELIC_APP_NAME", previous),
        else: System.delete_env("NEW_RELIC_APP_NAME")
    end)
  end

  test "runtime diagnostics omit arguments, payloads and crash context" do
    for msg <- [{:report, %{state: "private"}}, {:string, "private"}, {~c"~s", ["private"]}] do
      meta = %{mfa: {:gen_server, :terminate, 10}, crash_reason: "private"}
      safe = LogFormatter.filter(%{meta: meta, msg: msg}, "Elixir.Fixture.")
      refute inspect(safe) =~ "private"
      assert inspect(safe.msg) =~ "gen_server.terminate/10"
    end
  end

  test "application diagnostics preserve only approved metadata" do
    message = {:string, "session unavailable"}
    meta = %{mfa: {Fixture.Session, :open, 1}, reason: :timeout, user_id: 42}
    safe = LogFormatter.filter(%{meta: meta, msg: message}, "Elixir.Fixture.")
    assert safe.msg == message
    assert safe.meta == Map.delete(meta, :user_id)
  end

  test "exception messages and response bodies never become reason labels" do
    assert LogFormatter.reason({:error, %RuntimeError{message: "secret"}}) == RuntimeError
    assert LogFormatter.reason({:error, "secret"}) == :unknown
    assert LogFormatter.reason({:timeout, "secret"}) == :timeout
  end

  for {label, app_name, entity} <- [
        {"tags the line with the New Relic entity", "ItsBagelBot-ControlsGateway",
         %{"entity.name" => "ItsBagelBot-ControlsGateway"}},
        {"leaves the entity off without an app name", nil, %{}}
      ] do
    test label do
      if unquote(app_name),
        do: System.put_env("NEW_RELIC_APP_NAME", unquote(app_name)),
        else: System.delete_env("NEW_RELIC_APP_NAME")

      line =
        LogFormatter.format(:info, ["TTS event ", "delivered"], {{2026, 11, 21}, {12, 0, 0, 0}},
          user_id: "42",
          event_id: "evt",
          trace_id: "5292b5d5721e379066e91a8897b7901a",
          reason: :timeout
        )
        |> IO.iodata_to_binary()

      assert String.ends_with?(line, "\n")

      assert JSON.decode!(line) ==
               Map.merge(
                 %{
                   "level" => "info",
                   "message" => "TTS event delivered",
                   "reason" => "timeout"
                 },
                 unquote(Macro.escape(entity))
               )
    end
  end
end
