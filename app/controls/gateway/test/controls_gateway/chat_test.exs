# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.ChatTest do
  use ControlsGateway.IntegrationCase, async: false

  import ControlsGateway.TestSupport.Await

  alias ControlsGateway.Chat.{Fanout, Viewer}
  alias ControlsGateway.Overlays
  alias ControlsGateway.TestSupport.{HttpClient, Streams}

  @moduletag :tmp_dir
  @moduletag jetstream: true

  @resolve "rpc.internal.projector.overlays.resolve"
  @token Base.url_encode64(:binary.copy(<<71>>, 32), padding: false)
  @link {"authorization", "Bearer " <> @token}
  @at "2026-12-14T10:00:00Z"
  @chatbox %{
    "kind" => "system",
    "template" => "chatbox",
    "widget" => %{"kind" => "chatbox", "settings" => %{}}
  }
  @overlay %{
    user_id: 7,
    overlay_id: 11,
    kind: "system",
    revision: 3,
    generation: 5,
    allowed: true,
    premium: true,
    usage: %{section: "system", kind: "chatbox", variant: "-"}
  }
  @removals [
    %{kind: "message_deleted", id: "msg-1"},
    %{kind: "user_cleared", user: %{id: "456"}},
    %{kind: "chat_cleared"}
  ]
  @refused [
    {"standard", %{channel: "8"}},
    {"standard", %{v: 2}},
    {"standard", %{at: "yesterday"}},
    {"standard", %{event_id: ""}},
    {"standard", %{kind: "chat_cleared"}},
    {"standard", %{user: %{id: "viewer", name: "Name", login: "login"}}},
    {"standard", %{user: %{id: "456", name: "Name", login: "login", color: "red"}}},
    {"standard", %{badges: [1]}},
    {"premium", %{message: %{text: "hi", parts: [%{t: "image", text: "hi"}]}}},
    {"moderation", %{}},
    {"moderation", %{kind: "user_cleared", user: %{id: "viewer"}}},
    {"moderation", %{kind: "message_deleted", id: 9}}
  ]

  setup tags do
    put_env(:overlay_check_ms, 600_000)
    put_env(:overlay_recheck_ms, 100)
    put_env(:chat_presence_ms, tags[:presence_ms] || 15_000)

    Streams.provision(30_000_000_000)
    Enum.each(Overlays.children(), &start_supervised!/1)

    doc = tags[:document] || @chatbox
    overlay = Map.merge(@overlay, %{document: doc, kind: doc["kind"]})
    agent = start_supervised!({Agent, fn -> overlay end})
    serve(@resolve, fn -> Agent.get(agent, & &1) end)
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "chat.presence.*")
    %{agent: agent}
  end

  test "a visible chat widget leases its channel and gets both tiers in order", %{
    http_port: port
  } do
    live = events(port)
    assert %{"rev" => rev, "boot" => boot} = lease(["7"])
    assert rev >= 1
    assert boot =~ ~r/\A[A-Za-z0-9_-]+\z/

    {live, sent} =
      Enum.reduce(["standard", "premium"], {live, []}, fn tier, {live, sent} ->
        facts = [chat_fact("a-" <> tier), chat_fact("b-" <> tier)]
        Enum.each(facts, &publish("chat.#{tier}.7", &1))
        sent = sent ++ decoded(facts)
        {HttpClient.await(live, &(length(items(&1)) == length(sent))), sent}
      end)

    assert items(live) == sent
    HttpClient.close(live)
  end

  test "each chat message gets its own frame with the original bytes", %{http_port: port} do
    live = events(port)
    lease(["7"])
    accented = %{user: %{id: "9", name: "Ünï", login: "uni"}}
    facts = [chat_fact("first"), chat_fact("second", accented)]
    Enum.each(facts, &publish("chat.standard.7", &1))
    live = HttpClient.await(live, &(length(items(&1)) == length(facts)))
    assert Enum.all?(facts, &String.contains?(live.body, frame([&1])))
    HttpClient.close(live)
  end

  test "tier changes and removals preserve arrival order", %{http_port: port} do
    live = events(port)
    lease(["7"])
    standard = chat_fact("standard")
    premium = chat_fact("premium")
    removals = Enum.map(@removals, &removal/1)
    publish("chat.standard.7", standard)
    publish("chat.premium.7", premium)
    Enum.each(removals, &publish("chat.moderation.7", &1))
    expected = decoded([standard, premium | removals])
    live = HttpClient.await(live, &(length(items(&1)) == length(expected)))
    assert items(live) == expected
    HttpClient.close(live)
  end

  test "facts that do not fit their lane never reach the page", %{http_port: port} do
    live = events(port)
    lease(["7"])
    valid = chat_fact("valid")
    spread = valid |> Jason.decode!() |> Jason.encode!(pretty: true)
    shaped = for {lane, change} <- @refused, do: {lane, chat_fact("refused", change)}
    refused = shaped ++ [{"standard", "nope"}, {"standard", spread}, {"moderation", "[]"}]

    Enum.each(refused, fn {lane, body} -> publish("chat.#{lane}.7", body) end)
    publish("chat.standard.7", valid)
    live = HttpClient.await(live, &String.contains?(&1.body, frame([valid])))
    assert length(frames(live)) == 1
    HttpClient.close(live)
  end

  for kind <- ~w(powered songqueue) do
    @tag document: %{"kind" => "system", "template" => kind}
    test "#{kind} leaves chat unleased and unread", %{http_port: port} do
      live = events(port)
      refute ["7"] in leases(300)
      publish("chat.standard.7", chat_fact("unseen"))
      live = HttpClient.drain(live, 300)
      assert frames(live) == []
      HttpClient.close(live)
    end
  end

  test "a frame from a watch the stream does not hold is not written", %{http_port: port} do
    live = events(port)
    lease(["7"])
    signal_streams({:chat, make_ref(), frame([chat_fact("stale")])})
    current = chat_fact("current")
    publish("chat.standard.7", current)
    live = HttpClient.await(live, &String.contains?(&1.body, frame([current])))
    assert length(frames(live)) == 1
    HttpClient.close(live)
  end

  test "streams of one broadcaster share a lease until the last closes", %{http_port: port} do
    first = events(port)
    assert %{"boot" => boot, "rev" => rev} = lease(["7"])
    second = events(port)
    shared = chat_fact("shared")
    publish("chat.standard.7", shared)

    [first, second] =
      for live <- [first, second] do
        live = HttpClient.await(live, &String.contains?(&1.body, frame([shared])))
        assert length(frames(live)) == 1
        live
      end

    HttpClient.close(first)
    assert leases(300) == []
    kept = chat_fact("kept")
    publish("chat.standard.7", kept)
    second = HttpClient.await(second, &String.contains?(&1.body, frame([kept])))
    HttpClient.close(second)
    assert lease([]) == %{"v" => 1, "boot" => boot, "rev" => rev + 1, "channels" => []}
  end

  @tag presence_ms: 100
  test "the lease is renewed as the full set with a rising revision", %{http_port: port} do
    live = events(port)
    notices = for _renewal <- 1..3, do: lease(["7"])
    revs = Enum.map(notices, & &1["rev"])
    assert revs == Enum.sort(Enum.uniq(revs))
    assert [_boot] = notices |> Enum.map(& &1["boot"]) |> Enum.uniq()
    HttpClient.close(live)
    lease([])
    assert leases(300) == []
  end

  test "a blocked writer cannot fill its mailbox or delay other viewers", %{http_port: port} do
    live = events(port)
    lease(["7"])
    token = make_ref()
    Fanout.watch("7", token)
    assert Fanout.attached?()
    [first | rest] = facts = Enum.map(1..40, &chat_fact("ordered-#{&1}"))
    Enum.each(facts, &publish("chat.standard.7", &1))
    live = HttpClient.await(live, &(length(items(&1)) == length(facts)))
    assert items(live) == decoded(facts)
    assert_received {:chat, ^token, initial}
    assert initial == frame([first])
    Fanout.written(make_ref())
    assert Fanout.attached?()
    refute_received {:chat, ^token, _}
    Fanout.written(token)
    assert_receive {:chat, ^token, resumed}, 1_000
    assert IO.iodata_to_binary(resumed) == Enum.map_join(rest, &frame([&1]))
    Fanout.unwatch()
    HttpClient.close(live)
  end

  test "a stalled viewer resumes with fresh frames only" do
    token = make_ref()

    viewer =
      %Viewer{pid: self(), token: token}
      |> Viewer.offer("initial", 0)
      |> Viewer.offer("expired", 1)
      |> Viewer.offer("fresh", 3_002)
      |> Viewer.offer("last", 4_000)

    assert_received {:chat, ^token, "initial"}
    refute_received {:chat, ^token, _}
    Viewer.written(viewer, token, 6_003)
    assert_received {:chat, ^token, ["last"]}
  end

  test "losing the connection while subscribing keeps the fanout and watchers alive" do
    eventually(&Fanout.attached?/0)
    fanout = Process.whereis(Fanout)
    conn = Platform.Nats.connection_pid(:gnat_jetstream)
    monitor = Process.monitor(conn)
    token = make_ref()
    :sys.suspend(fanout)

    try do
      Fanout.watch("7", token)
      Process.exit(conn, :kill)
      assert_receive {:DOWN, ^monitor, :process, ^conn, _}, 1_000
    after
      :sys.resume(fanout)
    end

    eventually(&Fanout.attached?/0)
    assert Process.whereis(Fanout) == fanout
    fact = chat_fact("recovered")
    publish("chat.standard.7", fact)
    assert_receive {:chat, ^token, delivered}, 1_000
    assert delivered == frame([fact])
    Fanout.unwatch()
  end

  test "a stream following chat is handed off when the fanout restarts", %{http_port: port} do
    live = events(port)
    %{"boot" => boot} = lease(["7"])
    Process.exit(Process.whereis(Fanout), :kill)
    live = HttpClient.await(live, &String.contains?(&1.body, "event: reconnect\n"))
    HttpClient.close(live)

    eventually(&Fanout.attached?/0)
    next = events(port)
    assert %{"boot" => restarted, "rev" => rev} = lease(["7"])
    assert restarted != boot
    assert rev in 1..2
    fact = chat_fact("after-restart")
    publish("chat.standard.7", fact)
    HttpClient.close(HttpClient.await(next, &String.contains?(&1.body, frame([fact]))))
  end

  test "chat resumes on the next stream after the NATS connection drops", %{http_port: port} do
    live = events(port)
    %{"boot" => boot, "rev" => rev} = lease(["7"])
    before = chat_fact("before-disconnect")
    publish("chat.standard.7", before)
    live = HttpClient.await(live, &String.contains?(&1.body, frame([before])))
    Process.exit(Platform.Nats.connection_pid(:gnat_jetstream), :kill)
    live = HttpClient.await(live, & &1.done)
    assert live.body =~ "event: reconnect\n"
    assert items(live) == decoded([before])

    eventually(&Fanout.attached?/0)
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "chat.presence.*")
    next = events(port)
    assert %{"boot" => ^boot, "rev" => resumed} = lease(["7"])
    assert resumed > rev
    fact = chat_fact("after-reconnect")
    publish("chat.standard.7", fact)
    next = HttpClient.await(next, &String.contains?(&1.body, frame([fact])))
    assert items(next) == decoded([fact])
    HttpClient.close(next)
  end

  test "chat unavailability does not take other gateway routes offline", %{http_port: port} do
    eventually(fn -> readyz(port) == 200 end)
    stop_supervised!(Fanout)
    assert readyz(port) == 200
  end

  defp readyz(port), do: HttpClient.request(port, "GET", "/readyz").status

  defp signal_streams(message) do
    pids = Registry.select(ControlsGateway.Connections, [{{:_, :"$1", :_}, [], [:"$1"]}])
    Enum.each(pids, &send(&1, message))
  end

  defp serve(subject, reply) do
    responder = start_supervised!({Task, fn -> respond(reply) end}, id: subject)
    {:ok, _} = Gnat.sub(:gnat_rpc, responder, subject)
  end

  defp respond(reply) do
    receive do
      {:msg, %{reply_to: to}} ->
        :ok = Gnat.pub(:gnat_rpc, to, Jason.encode!(reply.()))
        respond(reply)
    end
  end

  defp events(port) do
    live =
      port
      |> HttpClient.open("GET", "/o/events", headers: [@link])
      |> HttpClient.await(&String.contains?(&1.body, "event: ready\n"))

    assert %{status: 200, done: false} = live
    live
  end

  defp publish(subject, body), do: :ok = Gnat.pub(:gnat_jetstream, subject, body)

  defp lease(channels) do
    receive do
      {:msg, %{topic: "chat.presence." <> boot, body: body}} ->
        case Jason.decode!(body) do
          %{"v" => 1, "channels" => ^channels} = notice -> Map.put(notice, "boot", boot)
          _other -> lease(channels)
        end
    after
      5_000 -> flunk("no chat lease for #{inspect(channels)}")
    end
  end

  defp leases(wait_ms) do
    receive do
      {:msg, %{topic: "chat.presence." <> _boot, body: body}} ->
        [Jason.decode!(body)["channels"] | leases(wait_ms)]
    after
      wait_ms -> []
    end
  end

  defp chat_fact(id, change \\ %{}) do
    %{
      v: 1,
      channel: "7",
      event_id: "evt-" <> id,
      kind: "chat",
      id: id,
      at: @at,
      user: %{id: "456", name: "Name", login: "login", color: "#123456"},
      badges: ["subscriber"],
      message: %{
        text: "hi Kappa",
        parts: [%{t: "text", text: "hi "}, %{t: "emote", id: "25", text: "Kappa"}]
      }
    }
    |> Map.merge(change)
    |> Jason.encode!()
  end

  defp removal(%{kind: kind} = fact) do
    %{v: 1, channel: "7", event_id: "evt-" <> kind, at: @at}
    |> Map.merge(fact)
    |> Jason.encode!()
  end

  defp frame(facts), do: ~s(event: chat\ndata: {"items":[) <> Enum.join(facts, ",") <> "]}\n\n"

  defp frames(live) do
    ~r/event: chat\ndata: (.*)\n\n/
    |> Regex.scan(live.body, capture: :all_but_first)
    |> Enum.map(fn [json] -> Jason.decode!(json) end)
  end

  defp items(live), do: Enum.flat_map(frames(live), & &1["items"])

  defp decoded(facts), do: Enum.map(facts, &Jason.decode!/1)
end
