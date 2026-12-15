# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats.CohortSenderTest do
  use ExUnit.Case, async: true

  alias Ingress.Nats.CohortSender

  defmodule BarrierGnat do
    use GenServer

    def start_link(opts), do: GenServer.start_link(__MODULE__, opts)

    @impl true
    def init(opts) do
      {:ok,
       %{
         expected: Keyword.fetch!(opts, :expected),
         owner: Keyword.fetch!(opts, :owner),
         calls: []
       }}
    end

    @impl true
    def handle_call({:pub, _subject, _payload, _opts}, from, state) do
      calls = [from | state.calls]

      if length(calls) == state.expected do
        Enum.each(calls, &GenServer.reply(&1, :ok))
        send(state.owner, {:coalesced, length(calls)})
        {:noreply, %{state | calls: []}}
      else
        {:noreply, %{state | calls: calls}}
      end
    end
  end

  test "fans one cohort into simultaneous public Gnat calls" do
    {:ok, connection} = start_supervised({BarrierGnat, expected: 3, owner: self()})
    senders = CohortSender.start(3)
    on_exit(fn -> CohortSender.stop(senders) end)

    requests =
      for id <- 1..3 do
        {id, "twitch.ingress.event.standard", "{}", reply_to: "_INBOX.#{id}"}
      end

    assert CohortSender.publish(senders, connection, requests, 1_000) |> Enum.sort() == [
             {1, :ok},
             {2, :ok},
             {3, :ok}
           ]

    assert_received {:coalesced, 3}
  end

  test "the ordered batch lane pipelines the entire body before collecting its result" do
    {:ok, connection} = start_supervised({BarrierGnat, expected: 3, owner: self()})
    [sender] = senders = CohortSender.start(1)
    on_exit(fn -> CohortSender.stop(senders) end)

    body = for i <- 1..3, do: {"twitch.ingress.event.standard", Integer.to_string(i), []}

    assert :ok = CohortSender.publish_body(sender, connection, body, 1_000)
    assert_received {:coalesced, 3}
  end

  test "a stalled body sender times out and cannot leak a late reply" do
    {:ok, connection} = start_supervised({BarrierGnat, expected: 1, owner: self()})
    [sender] = CohortSender.start(1)
    ref = Process.monitor(sender)
    :erlang.suspend_process(sender)
    body = [{"twitch.ingress.event.standard", "{}", []}]

    assert {:error, :publish_timeout} = CohortSender.publish_body(sender, connection, body, 20)
    :erlang.resume_process(sender)
    CohortSender.stop([sender])
    assert_receive {:DOWN, ^ref, :process, ^sender, :normal}, 1000
    refute_received {:published, _, _}
    assert {:error, :sender_down} = CohortSender.publish_body(sender, connection, body, 1000)
  end

  test "a wedged connection costs one timeout for the whole lane, not one per write" do
    {:ok, connection} = start_supervised({BarrierGnat, expected: 99, owner: self()})
    senders = CohortSender.start(1)
    on_exit(fn -> CohortSender.stop(senders) end)

    requests =
      for id <- 1..4 do
        {id, "twitch.ingress.event.standard", "{}", reply_to: "_INBOX.#{id}"}
      end

    started = System.monotonic_time(:millisecond)
    results = CohortSender.publish(senders, connection, requests, 200)
    elapsed = System.monotonic_time(:millisecond) - started

    assert Enum.sort(results) == [
             {1, {:error, :publish_timeout}},
             {2, {:error, :publish_timeout}},
             {3, {:error, :publish_timeout}},
             {4, {:error, :publish_timeout}}
           ]

    assert elapsed < 600
  end
end
