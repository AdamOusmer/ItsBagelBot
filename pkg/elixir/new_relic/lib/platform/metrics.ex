# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
defmodule Platform.Metrics do
  @moduledoc "Hot-path ETS counters flushed periodically through a reporter."
  use GenServer
  require Logger

  @default_flush_ms 1_000

  def child_spec(opts) do
    %{id: Keyword.fetch!(opts, :name), start: {__MODULE__, :start_link, [opts]}}
  end

  def start_link(opts) do
    GenServer.start_link(__MODULE__, opts, name: Keyword.fetch!(opts, :name))
  end

  def count(table, metric, value \\ 1) do
    :ets.update_counter(table, metric, {2, value}, {metric, 0})
    :ok
  rescue
    ArgumentError -> :ok
  end

  def measure(table, stage, fun) when is_atom(stage) and is_function(fun, 0) do
    start = System.monotonic_time(:microsecond)

    try do
      fun.()
    after
      observe(table, stage, System.monotonic_time(:microsecond) - start)
    end
  end

  defguardp valid_duration(us) when is_integer(us) and us >= 0

  def observe(table, stage, us) when is_atom(stage) and valid_duration(us) do
    key = {:stage, stage, bucket(us)}
    :ets.update_counter(table, key, [{2, 1}, {3, us}], {key, 0, 0})
    :ok
  rescue
    ArgumentError -> :ok
  end

  defp bucket(us) when us <= 100, do: "Le100us"
  defp bucket(us) when us <= 1_000, do: "Le1ms"
  defp bucket(us) when us <= 10_000, do: "Le10ms"
  defp bucket(us) when us <= 100_000, do: "Le100ms"
  defp bucket(us) when us <= 500_000, do: "Le500ms"
  defp bucket(_), do: "Gt500ms"

  def flush(server), do: GenServer.call(server, :flush)

  def snapshot(server) do
    Map.new(:ets.tab2list(server), fn
      {key, calls, us} -> {key, {calls, us}}
      counter -> counter
    end)
  end

  @impl true
  def init(opts) do
    table = Keyword.fetch!(opts, :name)

    :ets.new(table, [
      :named_table,
      :public,
      :set,
      write_concurrency: true,
      decentralized_counters: true
    ])

    state = %{
      table: table,
      prefix: Keyword.fetch!(opts, :prefix),
      flush_ms: Keyword.get(opts, :flush_ms, @default_flush_ms),
      reporter: Keyword.get(opts, :reporter, Platform.NewRelic)
    }

    schedule(state.flush_ms)
    {:ok, state}
  end

  @impl true
  def handle_call(:flush, _from, state) do
    flush_counters(state)
    {:reply, :ok, state}
  end

  @impl true
  def handle_info(:flush, state) do
    flush_counters(state)
    schedule(state.flush_ms)
    {:noreply, state}
  end

  defp flush_counters(state) do
    Enum.each(:ets.tab2list(state.table), &flush_row(state, &1))
  end

  defp flush_row(state, {{:stage, stage, bucket} = key, calls, us}) when calls > 0 do
    :ets.update_counter(state.table, key, [{2, -calls}, {3, -us}])
    metric = "Profile/#{Macro.camelize(Atom.to_string(stage))}/#{bucket}"
    Logger.debug("stage=#{stage} bucket=#{bucket} calls=#{calls} elapsed_us=#{us}")
    export(state, metric <> "/Calls", calls)
    export(state, metric <> "/TimeUs", us)
  end

  defp flush_row(state, {metric, value}) when value != 0 do
    :ets.update_counter(state.table, metric, {2, -value})
    export(state, metric, value)
  end

  defp flush_row(_, _), do: :ok

  defp export(state, metric, value) do
    unless report(state, metric, value), do: count(state.table, metric, value)
  end

  defp report(state, metric, value) do
    reporter(state.reporter).increment(state.prefix <> metric, value) == :ok
  rescue
    _ -> false
  catch
    _, _ -> false
  end

  defp reporter(fun) when is_function(fun, 0), do: fun.()
  defp reporter(module), do: module

  defp schedule(ms), do: Process.send_after(self(), :flush, ms)
end
