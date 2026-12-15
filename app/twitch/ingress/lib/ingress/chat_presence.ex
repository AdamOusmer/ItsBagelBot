# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ChatPresence do
  use GenServer

  alias Ingress.Trials

  @table __MODULE__.Leases
  @subject_prefix "chat.presence."
  @lease_ms 45_000
  @sweep_ms 15_000

  def start_link(opts \\ []), do: GenServer.start_link(__MODULE__, opts, name: __MODULE__)

  def subject, do: @subject_prefix <> "*"

  @spec demanded?(String.t() | nil) :: boolean()
  def demanded?(channel) when is_binary(channel) do
    now = now_ms()
    spec = [{{{channel, :_}, :"$1"}, [{:>, :"$1", now}], [true]}]

    case :ets.select(@table, spec, 1) do
      {[true], _continuation} -> true
      _ -> false
    end
  rescue
    ArgumentError -> false
  end

  def demanded?(_channel), do: false

  @spec renew(String.t(), binary()) :: :ok | :invalid
  def renew(@subject_prefix <> gateway, body) when gateway != "" do
    received_at = now_ms()

    with false <- String.contains?(gateway, "."),
         {:ok, %{"v" => 1, "rev" => rev, "channels" => channels}} <- Platform.Sift.decode(body),
         true <- revision?(rev),
         true <- channel_ids?(channels) do
      GenServer.cast(__MODULE__, {:renew, gateway, rev, MapSet.new(channels), received_at})
    else
      _ -> :invalid
    end
  end

  def renew(_subject, _body), do: :invalid

  defp revision?(rev), do: is_integer(rev) and rev > 0

  defp channel_ids?(channels) when is_list(channels), do: Enum.all?(channels, &Trials.valid_id?/1)
  defp channel_ids?(_channels), do: false

  @impl true
  def init(opts) do
    :ets.new(@table, [:ordered_set, :protected, :named_table, read_concurrency: true])

    state = %{
      gateways: %{},
      lease_ms: Keyword.get(opts, :lease_ms, @lease_ms),
      sweep_ms: Keyword.get(opts, :sweep_ms, @sweep_ms)
    }

    Process.send_after(self(), :sweep, state.sweep_ms)
    {:ok, state}
  end

  @impl true
  def handle_cast({:renew, gateway, rev, channels, received_at}, state) do
    expires_at = received_at + state.lease_ms
    now = now_ms()
    current = Map.get(state.gateways, gateway)

    if expires_at <= now or superseded?(current, rev, now) do
      {:noreply, state}
    else
      next = %{rev: rev, channels: channels, expires_at: expires_at}
      {:noreply, lease(state, gateway, current, next)}
    end
  end

  @impl true
  def handle_info(:sweep, state) do
    now = now_ms()

    {expired, live} =
      Map.split_with(state.gateways, fn {_gateway, lease} -> lease.expires_at <= now end)

    Enum.each(expired, fn {gateway, lease} -> release(gateway, lease.channels) end)
    Process.send_after(self(), :sweep, state.sweep_ms)
    {:noreply, %{state | gateways: live}}
  end

  defp superseded?(%{rev: current, expires_at: expires_at}, rev, now),
    do: current >= rev and expires_at > now

  defp superseded?(nil, _rev, _now), do: false

  defp lease(state, gateway, current, next) do
    previous = if current, do: current.channels, else: MapSet.new()
    release(gateway, MapSet.difference(previous, next.channels))
    :ets.insert(@table, Enum.map(next.channels, &{{&1, gateway}, next.expires_at}))
    %{state | gateways: Map.put(state.gateways, gateway, next)}
  end

  defp release(gateway, channels),
    do: Enum.each(channels, &:ets.delete(@table, {&1, gateway}))

  defp now_ms, do: System.monotonic_time(:millisecond)
end

defmodule Ingress.ChatPresence.Feed do
  use Ingress.RpcServer, log: "chat presence"

  @impl true
  def request(%{topic: topic, body: body}) do
    Ingress.ChatPresence.renew(topic, body)
    :ok
  end
end
