# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.Nats.SubscriptionRecovery do
  use GenServer
  alias Platform.{Backoff, Nats}

  def start_link(opts), do: GenServer.start_link(__MODULE__, opts, name: __MODULE__)

  def ready? do
    GenServer.call(__MODULE__, :ready, 500)
  catch
    :exit, _ -> false
  end

  @impl true
  def init(opts) do
    names = Keyword.fetch!(opts, :connections)
    :logger.remove_handler(__MODULE__)
    :ok = :logger.add_handler(__MODULE__, __MODULE__, %{level: :error, config: %{names: names}})
    {:ok, %{pending: %{}, delays: %{}, reset: nil}}
  end

  @impl true
  def terminate(_, _), do: :logger.remove_handler(__MODULE__)

  # Gnat emits asynchronous subscription denials here after returning a successful SID.
  def log(
        %{
          meta: %{pid: pid},
          msg:
            {:report,
             %{
               report: [
                 type: :gnat_error_from_broker,
                 message: "Permissions Violation for Subscription" <> _
               ]
             }}
        },
        %{config: %{names: names}}
      ) do
    with name when is_atom(name) and not is_nil(name) <-
           Enum.find(names, &(Process.whereis(&1) == pid)),
         owner when is_pid(owner) <- Process.whereis(__MODULE__) do
      send(owner, {:denied, name, pid})
    end

    :ok
  end

  def log(_, _), do: :ok

  @impl true
  def handle_call(:ready, _, state), do: {:reply, map_size(state.pending) == 0, state}

  @impl true
  def handle_info({:denied, name, pid}, state) do
    if Process.whereis(name) == pid and state.pending[name] != pid do
      delay = Map.get(state.delays, name, 1000)
      Process.send_after(self(), {:rotate, name, pid}, Backoff.between_ms(div(delay, 2), delay))
      Process.monitor(pid)

      :telemetry.execute([:platform, :nats, :subscription_denied], %{count: 1}, %{
        connection: name
      })

      {:noreply,
       %{
         state
         | pending: Map.put(state.pending, name, pid),
           delays: Map.put(state.delays, name, min(30000, delay * 2))
       }}
    else
      {:noreply, state}
    end
  end

  def handle_info({:rotate, name, pid}, state) do
    if Process.whereis(name) == pid and state.pending[name] == pid, do: Nats.stop(pid)
    {:noreply, state}
  end

  def handle_info({:DOWN, _, :process, pid, _}, state) do
    pending = Map.reject(state.pending, fn {_, owner} -> owner == pid end)
    if state.reset, do: Process.cancel_timer(state.reset)
    reset = :erlang.start_timer(60000, self(), :reset)
    {:noreply, %{state | pending: pending, reset: reset}}
  end

  def handle_info({:timeout, ref, :reset}, %{reset: ref, pending: pending} = state)
      when map_size(pending) == 0, do: {:noreply, %{state | delays: %{}, reset: nil}}

  def handle_info({:timeout, _, :reset}, state), do: {:noreply, state}
end
