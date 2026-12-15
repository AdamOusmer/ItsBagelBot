# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Pending do
  use GenServer

  alias ControlsGateway.{Metrics, Subjects}
  alias Platform.Nats.{Ack, Planes}

  @max_age_ms 300_000
  @unsubscribe_ms 15_000
  @settlement_grace_ms 50
  @close_metrics %{nak: "Ack/NakOnClose", progress: "Ack/ProgressOnHandoff"}

  @spec start(pid(), pos_integer(), %Planes{}) :: pid()
  def start(owner, user_id, jetstream) do
    {:ok, pid} = GenServer.start(__MODULE__, {owner, user_id, jetstream})
    pid
  end

  @spec track(pid(), binary()) :: :ok | {:error, term()}
  def track(pending, ack), do: GenServer.call(pending, {:track, ack})

  @spec handoff(pid()) :: :ok
  def handoff(pending), do: GenServer.cast(pending, :handoff)

  @spec acknowledge(pos_integer(), binary()) :: :ok | {:error, term()}
  def acknowledge(user_id, ack) do
    with :ok <- Ack.ack(:jetstream, ack) do
      case Planes.publish(:jetstream, Subjects.overlay_settled(user_id), ack) do
        :ok ->
          :ok

        _failed ->
          Metrics.count("Ack/SettlementFailed")
          :ok
      end
    end
  end

  @impl true
  def init({owner, user_id, jetstream}) do
    state = %{
      owner: Process.monitor(owner),
      topic: Subjects.overlay_settled(user_id),
      conn: jetstream,
      sid: nil,
      mode: :open,
      acks: %{}
    }

    {:ok, state, :hibernate}
  end

  @impl true
  def handle_call({:track, ack}, _from, state) do
    case subscribe(state) do
      {:ok, sid} ->
        acks =
          Map.put_new_lazy(state.acks, ack, fn ->
            :erlang.start_timer(@max_age_ms, self(), ack)
          end)

        {:reply, :ok, %{state | sid: sid, acks: acks}}

      {:error, _reason} = error ->
        {:reply, error, state}
    end
  end

  defp subscribe(%{sid: nil} = state), do: Planes.subscribe(state.conn, self(), state.topic)
  defp subscribe(state), do: {:ok, state.sid}

  @impl true
  def handle_cast(:handoff, state), do: {:noreply, %{state | mode: :handoff}}

  @impl true
  def handle_info({:msg, %{sid: sid, body: ack}}, %{sid: sid} = state) do
    {timer, acks} = Map.pop(state.acks, ack)
    if timer, do: Process.cancel_timer(timer, async: true, info: false)
    continue(%{state | acks: acks})
  end

  def handle_info({:timeout, timer, ack}, state) do
    case state.acks do
      %{^ack => ^timer} -> continue(%{state | acks: Map.delete(state.acks, ack)})
      _ -> continue(state)
    end
  end

  def handle_info(:timeout, state) do
    Planes.unsubscribe(state.conn, state.sid)
    {:noreply, %{state | sid: nil}, :hibernate}
  end

  def handle_info({:DOWN, ref, :process, _pid, reason}, %{owner: ref} = state) do
    count_client_close(reason)
    Process.send_after(self(), {:release, close_action(state.mode, reason)}, @settlement_grace_ms)
    continue(%{state | owner: nil})
  end

  def handle_info({:release, action}, state) do
    Enum.each(state.acks, fn {ack, _timer} -> release(ack, action) end)
    {:stop, :normal, state}
  end

  def handle_info(_other, state), do: continue(state)

  defp continue(%{acks: acks} = state) when map_size(acks) > 0, do: {:noreply, state}
  defp continue(%{owner: nil} = state), do: {:stop, :normal, state}
  defp continue(%{sid: nil} = state), do: {:noreply, state, :hibernate}
  defp continue(state), do: {:noreply, state, @unsubscribe_ms}

  defp close_action(:handoff, reason) when reason != :normal, do: :progress
  defp close_action(_mode, _reason), do: :nak

  defp count_client_close(:normal), do: :ok
  defp count_client_close(_reason), do: Metrics.count("Stream/Closed/client")

  defp release(ack, action) do
    case publish(action, ack) do
      :ok -> Metrics.count(Map.fetch!(@close_metrics, action))
      _failed -> Metrics.count("Ack/Failed")
    end
  end

  defp publish(:nak, ack), do: Ack.nak(:jetstream, ack)
  defp publish(:progress, ack), do: Ack.progress(:jetstream, ack)
end
