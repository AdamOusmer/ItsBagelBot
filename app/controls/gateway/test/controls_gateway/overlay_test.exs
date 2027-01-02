# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.OverlayTest do
  use ControlsGateway.IntegrationCase, async: false

  import ControlsGateway.TestSupport.Await

  alias ControlsGateway.Overlays
  alias ControlsGateway.Overlays.Handle
  alias ControlsGateway.TestSupport.{HttpClient, Streams}

  @moduletag :tmp_dir
  @moduletag jetstream: true

  @resolve "rpc.internal.projector.overlays.resolve"
  @token Base.url_encode64(:binary.copy(<<61>>, 32), padding: false)
  @unknown Base.url_encode64(:binary.copy(<<62>>, 32), padding: false)
  @broken Base.url_encode64(:binary.copy(<<63>>, 32), padding: false)
  @document %{
    "version" => 2,
    "kind" => "system",
    "template" => "powered",
    "config" => %{"every_minutes" => 15, "show_seconds" => 8}
  }
  @custom %{
    kind: "custom",
    premium: true,
    document: %{"version" => 2, "kind" => "custom"},
    usage: %{section: "custom", kind: "custom", variant: "-"}
  }
  @songs %{
    template: "songqueue",
    document: %{
      "version" => 2,
      "kind" => "system",
      "template" => "songqueue",
      "songs" => %{"style" => "glass", "up_next" => true}
    },
    usage: %{section: "system", kind: "songqueue", variant: "glass"}
  }
  @ack "$JS.ACK.OVERLAYS_STANDARD.overlays-standard.1.1.1.1.0"
  @env_keys [:overlay_cookie_key, :overlay_check_ms, :overlay_recheck_ms, :overlay_presence_ms]
  @overlay %{
    user_id: 7,
    overlay_id: 11,
    kind: "system",
    template: "powered",
    revision: 3,
    generation: 5,
    allowed: true,
    premium: false,
    document: @document,
    usage: %{section: "system", kind: "powered", variant: "-"}
  }

  setup tags do
    previous = Map.new(@env_keys, &{&1, Application.fetch_env(:controls_gateway, &1)})
    Application.put_env(:controls_gateway, :overlay_cookie_key, :crypto.strong_rand_bytes(32))
    Application.put_env(:controls_gateway, :overlay_check_ms, 600_000)
    Application.put_env(:controls_gateway, :overlay_recheck_ms, 100)
    Application.put_env(:controls_gateway, :overlay_presence_ms, 200)
    on_exit(fn -> Enum.each(previous, &restore_env/1) end)

    Streams.provision(30_000_000_000)
    Enum.each(Overlays.children(), &start_supervised!/1)

    overlay = Map.merge(@overlay, tags[:overlay] || %{})
    agent = start_supervised!({Agent, fn -> overlay end})
    responder = start_supervised!({Task, fn -> respond(agent) end})
    {:ok, _} = Gnat.sub(:gnat_rpc, responder, @resolve)
    %{agent: agent, responder: responder}
  end

  test "the overlay page is the powered page with the overlay policy", %{http_port: port} do
    assert %{status: 200, headers: %{"content-security-policy" => csp}, body: body} =
             HttpClient.request(port, "GET", "/o")

    assert %{body: ^body, headers: %{"content-security-policy" => powered}} =
             HttpClient.request(port, "GET", "/powered")

    refute csp == powered
    assert powered =~ "connect-src 'self'; base-uri"
    assert csp =~ "script-src 'self'; style-src 'self'; "

    assert csp =~ "connect-src 'self'; "
    refute csp =~ "frame-src"
  end

  test "wrong methods are refused with the allowed method", %{http_port: port} do
    for {method, path, allow} <- [
          {"POST", "/o", "GET"},
          {"GET", "/o/ack", "POST"},
          {"GET", "/o/progress", "POST"},
          {"GET", "/o/shown", "POST"},
          {"POST", "/o/doc", "GET"},
          {"POST", "/o/events", "GET, HEAD"}
        ] do
      assert %{status: 405, headers: %{"allow" => ^allow}} =
               HttpClient.request(port, method, path)
    end
  end

  test "requests carry the link token as a bearer and anything else is 401", %{http_port: port} do
    refused = [
      [],
      [signed(%{"token_hash" => sha(@token), "exp" => System.system_time(:second) + 60})],
      [{"authorization", "Bearer short"}],
      [{"authorization", "bearer " <> @token}],
      [{"authorization", @token}]
    ]

    for path <- ["/o/doc", "/o/events"], headers <- refused do
      assert %{status: 401} = HttpClient.request(port, "GET", path, headers: headers)
    end

    assert %{status: 200} = HttpClient.request(port, "GET", "/o/doc", headers: [link_header()])
    assert doc_reason(port, [link_header(@unknown)]) == "not_found"
  end

  test "each request answers for its own link, not for a session left by another", %{
    http_port: port
  } do
    left = signed(%{"token_hash" => sha(@token), "exp" => System.system_time(:second) + 60})
    assert doc_reason(port, [left, link_header(@unknown)]) == "not_found"
    assert %{status: 404} = HttpClient.request(port, "POST", "/o/session")
  end

  test "unknown tokens are not found, refusals are 503 and tokens never reach the logs", %{
    http_port: port
  } do
    log =
      ExUnit.CaptureLog.capture_log([level: :debug], fn ->
        assert doc_reason(port, [link_header(@unknown)]) == "not_found"

        assert %{status: 503} =
                 HttpClient.request(port, "GET", "/o/doc", headers: [link_header(@broken)])
      end)

    for token <- [@unknown, @broken, @token], do: refute(log =~ token)
  end

  @tag overlay: %{template: "mcsr", document: %{"kind" => "system", "template" => "mcsr"}}
  test "ranked pages receive only their channel's ranked state without polling documents", %{
    http_port: port
  } do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.presence.7")
    live = events(port, [link_header()])
    assert presence_notice("open")["template"] == "mcsr"

    for {channel, type} <- [{7, "songs"}, {8, "mcsr"}, {7, "mcsr"}] do
      :ok =
        Gnat.pub(
          :gnat_jetstream,
          "overlays.state.#{channel}",
          Jason.encode!(%{type: type, data: %{elo: 1600 + channel}})
        )
    end

    live = HttpClient.await(live, &String.contains?(&1.body, "event: mcsr\ndata: {\"elo\":1607}"))
    refute live.body =~ "event: songs"
    refute live.body =~ "1608}"
    HttpClient.close(live)
    assert presence_notice("closed")["template"] == "mcsr"
  end

  test "a system overlay is allowed for a free account", %{http_port: port} do
    assert %{status: 200, headers: headers, body: body} =
             HttpClient.request(port, "GET", "/o/doc", headers: [link_header()])

    assert headers["cache-control"] == "no-store"

    assert Jason.decode!(body) == %{
             "document" => @document,
             "revision" => 3,
             "premium" => false
           }
  end

  @tag overlay: %{kind: "custom", allowed: false, document: nil}
  test "a custom overlay without alpha opens a session and is refused with a reason", %{
    http_port: port
  } do
    assert %{status: 403, body: body} =
             HttpClient.request(port, "GET", "/o/doc", headers: [link_header()])

    assert Jason.decode!(body) == %{"reason" => "alpha_required"}
  end

  test "a rotated link is refused as not found", %{http_port: port, agent: agent} do
    update_overlay(agent, &Map.put(&1, :gone, true))
    assert doc_reason(port, [link_header()]) == "not_found"
  end

  test "events open for a valid session and announce revisions", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :revision, 4))
    check_now()
    data = HttpClient.await(live, &String.contains?(&1.body, "event: revision\ndata: 4\n\n"))
    HttpClient.close(data)
  end

  test "the live page and its stream identify the same renderer", %{http_port: port} do
    assert %{headers: %{"cache-control" => "no-store"}, body: body} =
             HttpClient.request(port, "GET", "/o")

    live = events(port, [link_header()])
    assert %{"page_version" => version} = HttpClient.ready(live)
    HttpClient.close(live)

    assert version =~ ~r/^[0-9a-f]{64}$/
    assert body =~ ~s(<meta name="overlay-version" content="#{version}">)
  end

  test "developer commands go only to connected sources for the selected owner and overlay", %{
    http_port: port
  } do
    live = events(port, [link_header()])

    for subject <- ["dev.overlay.source.7.12", "dev.overlay.source.8.11"] do
      assert {:error, :no_responders} = Gnat.request(:gnat_rpc, subject, ~s({"command":"test"}))
    end

    subject = "dev.overlay.source.7.11"

    assert {:ok, %{body: ~s({"sent":false})}} =
             Gnat.request(:gnat_rpc, subject, ~s({"command":"unknown"}))

    assert {:ok, %{body: ~s({"sent":true})}} =
             Gnat.request(:gnat_rpc, subject, ~s({"command":"test","payload":"ignored"}))

    data = HttpClient.await(live, &String.contains?(&1.body, "event: support"))
    assert data.body =~ ~s(event: support\ndata: {"command":"test"}\n\n)
    refute data.body =~ "unknown"
    HttpClient.close(data)
  end

  test "cache bypass refreshes page dependencies without changing the negotiated version", %{
    http_port: port
  } do
    path = "/o?fresh=01234567-1234-4567-89ab-0123456789ab"
    %{body: page} = HttpClient.request(port, "GET", path)
    %{body: next} = HttpClient.request(port, "GET", path)
    refute page == next
    refute page =~ "/o/runtime/"

    for asset <- [
          "base/page.css",
          "base/client.js",
          "kinds/songs/songs.js",
          "kinds/chatbox/renderer.js"
        ] do
      assert page =~ "/powered/#{asset}?v=#{ControlsGateway.Powered.Page.version()}&amp;fresh="
    end
  end

  test "events announce time, key and revision once subscribed", %{http_port: port} do
    live = events(port, [link_header()])

    key =
      :crypto.hash(:sha256, "overlay:7:11")
      |> binary_part(0, 9)
      |> Base.url_encode64(padding: false)

    assert %{"now" => now, "key" => ^key, "revision" => 3} = HttpClient.ready(live)
    assert abs(now - System.os_time(:millisecond)) < 5_000
    HttpClient.close(live)
  end

  test "events accept offers for their own template only", %{http_port: port} do
    live = events(port, [link_header()])

    assert {:error, :no_responders} = offer("tts", %{"event_id" => "other"})

    assert {:ok, %{body: ~s({"accepted":true})}} = offer("powered", %{"event_id" => "own"})
    HttpClient.close(HttpClient.await_alerts(live, 1))
  end

  test "an alert frame carries its id and the fields the page reads", %{http_port: port} do
    live = events(port, [link_header()])
    expires_at = "2026-11-23T12:00:00Z"

    assert {:ok, %{body: ~s({"accepted":true})}} =
             offer("powered", %{"event_id" => "evt-1", "x" => 1}, %{expires_at: expires_at})

    live = HttpClient.await_alerts(live, 1)
    assert live.body =~ "id: evt-1\nevent: alert\ndata: {"

    assert [
             %{
               "event_id" => "evt-1",
               "kind" => "powered",
               "expires_at" => ^expires_at,
               "data" => %{"x" => 1},
               "handle" => handle
             }
           ] = HttpClient.alerts(live)

    assert {:ok, @ack} = Handle.verify(7, handle)
    HttpClient.close(live)
  end

  for {name, from_data, expected} <- [
        {"the alert data", "2026-11-23T10:00:00Z", "2026-11-23T10:00:00Z"},
        {"the offer", nil, "2026-11-23T11:00:00Z"}
      ] do
    test "expires_at comes from #{name}", %{http_port: port} do
      live = events(port, [link_header()])
      data = alert_data("exp", unquote(from_data))
      assert {:ok, _reply} = offer("powered", data, %{expires_at: "2026-11-23T11:00:00Z"})
      live = HttpClient.await_alerts(live, 1)
      assert [%{"expires_at" => unquote(expected)}] = HttpClient.alerts(live)
      HttpClient.close(live)
    end
  end

  test "an alert is redelivered when its stream ends before the ack", %{http_port: port} do
    link = link_header()
    first = events(port, [link])
    publish_alert("replayed")
    HttpClient.close(HttpClient.await_alerts(first, 1))

    second = port |> reopen(link) |> HttpClient.await_alerts(1)

    assert [%{"event_id" => "replayed", "handle" => handle, "expires_at" => expires_at}] =
             HttpClient.alerts(second)

    assert {:ok, expires, _offset} = DateTime.from_iso8601(expires_at)
    assert DateTime.diff(expires, DateTime.utc_now()) in 240..300
    assert %{status: 204} = post(port, "/o/ack", %{handle: handle}, [link])
    eventually(fn -> Streams.stored(:standard) == 0 end)
    HttpClient.close(second)
  end

  test "an alert written to a stream stays queued until the page acks it", %{http_port: port} do
    live = events(port, [link_header()])
    publish_alert("unacked")
    live = HttpClient.await_alerts(live, 1)
    assert Streams.stored(:standard) == 1
    HttpClient.close(live)
  end

  test "an offer nobody accepts is requeued with growing delays", _context do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.session.7.powered")
    publish_alert("ladder")

    stamps =
      for delivered <- 1..3 do
        assert_receive {:msg, %{reply_to: reply, body: body}}, 5_000
        assert %{"delivered" => ^delivered} = Jason.decode!(body)
        :ok = Gnat.pub(:gnat_jetstream, reply, ~s({"accepted":false}))
        System.monotonic_time(:millisecond)
      end

    gaps = stamps |> Enum.chunk_every(2, 1, :discard) |> Enum.map(fn [from, to] -> to - from end)

    for {gap, minimum_ms} <- Enum.zip(gaps, [250, 1_000]) do
      assert gap >= minimum_ms - 20
    end
  end

  test "ack, progress and shown need the session, and handles signed for its user", %{
    http_port: port
  } do
    link = link_header()
    good = Handle.sign(7, @ack)
    foreign = Handle.sign(42, @ack)

    cases = [
      {"/o/ack", [], %{handle: good}, 401},
      {"/o/ack", [link], %{handle: good}, 204},
      {"/o/ack", [link], %{handle: foreign}, 404},
      {"/o/ack", [link], %{handle: "nope"}, 404},
      {"/o/ack", [link], %{handle: good, reason: "played"}, 204},
      {"/o/ack", [link], %{handle: good, reason: "late"}, 404},
      {"/o/progress", [], %{handles: [good]}, 401},
      {"/o/progress", [link], %{handles: [good]}, 204},
      {"/o/progress", [link], %{handles: [good, foreign]}, 404},
      {"/o/progress", [link], %{handles: List.duplicate(good, 33)}, 404},
      {"/o/shown", [], %{}, 401},
      {"/o/shown", [link_header(@unknown)], %{}, 403},
      {"/o/shown", [link], %{}, 204}
    ]

    for {path, headers, body, status} <- cases do
      assert %{status: ^status} = post(port, path, body, headers)
    end
  end

  test "ack reasons are counted", %{http_port: port} do
    link = link_header()
    handle = Handle.sign(7, @ack)

    reasons = [
      {"played", ["Ack/Ack"]},
      {"duplicate", ["Ack/Ack", "Page/DuplicateSkipped"]},
      {"expired", ["Ack/Ack", "Page/Expired"]},
      {"dropped", ["Ack/Ack", "Page/Dropped"]}
    ]

    for {reason, metrics} <- reasons do
      expected = Map.new(metrics, &{&1, counter(&1) + 1})
      assert %{status: 204} = post(port, "/o/ack", %{handle: handle, reason: reason}, [link])
      assert Map.new(metrics, &{&1, counter(&1)}) == expected
    end
  end

  test "HEAD mirrors GET for every stream outcome", %{http_port: port, agent: agent} do
    link = link_header()

    cases = [
      {%{}, [link], 200, nil},
      {%{}, [], 401, nil},
      {%{gone: true}, [link], 204, nil},
      {%{down: true}, [link], 503, "15"},
      {:planes, [link], 503, "1"}
    ]

    for {change, headers, status, retry_after} <- cases do
      prepare(change, agent)
      response = HttpClient.request(port, "HEAD", "/o/events", headers: headers)
      assert {response.status, response.headers["retry-after"]} == {status, retry_after}
    end
  end

  test "HEAD during drain is a 503 with retry-after 5", %{http_port: port} do
    on_exit(&ControlsGateway.Drain.reset!/0)
    assert ControlsGateway.Drain.run() == :ok
    response = HttpClient.request(port, "HEAD", "/o/events", headers: [link_header()])
    assert {response.status, response.headers["retry-after"]} == {503, "5"}
  end

  for plane <- [:gnat_jetstream, :gnat_rpc] do
    test "opening a stream while #{plane} is down is a 503 with a one second retry", %{
      http_port: port
    } do
      link = link_header()
      stop_supervised!(unquote(plane))

      assert %{status: 503, headers: %{"retry-after" => "1"}, body: ""} =
               HttpClient.request(port, "GET", "/o/events", headers: [link])
    end
  end

  test "a stream ends when its rpc connection drops", %{http_port: port} do
    put_env(:stream_force_close_ms, 300)
    live = events(port, [link_header()])
    before = counter("Stream/Closed/rpc_down")
    Process.exit(Platform.Nats.connection_pid(:gnat_rpc), :kill)
    assert HttpClient.await(live, & &1.done).done
    assert counter("Stream/Closed/rpc_down") > before
  end

  test "an unavailable check is retried until the link answers", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :down, true))
    check_now()
    live = HttpClient.drain(live, 300)
    refute live.done
    update_overlay(agent, &(&1 |> Map.delete(:down) |> Map.put(:revision, 4)))
    live = HttpClient.await(live, &String.contains?(&1.body, "event: revision\ndata: 4\n\n"))
    HttpClient.close(live)
  end

  test "a stream survives an unavailable link check", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :down, true))
    check_now()
    refute HttpClient.drain(live, 400).done
    HttpClient.close(live)
  end

  test "a stream ends when its NATS connection drops and the next one gets the offer", %{
    http_port: port
  } do
    link = link_header()
    live = events(port, [link])
    before = counter("Stream/Closed/nats_down")
    Process.exit(Platform.Nats.connection_pid(:gnat_jetstream), :kill)
    assert HttpClient.await(live, & &1.done).done
    assert counter("Stream/Closed/nats_down") > before

    next = reopen(port, link)

    assert {:ok, %{body: ~s({"accepted":true})}} =
             offer("powered", %{"event_id" => "after-reconnect"})

    HttpClient.close(HttpClient.await_alerts(next, 1))
  end

  test "events close when the link is rotated", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :gone, true))
    check_now()
    closed = HttpClient.await(live, & &1.done)
    assert closed.done
    HttpClient.close(closed)
  end

  for {name, id, keyed} <- [
        {"a rotation event for the user", 7, true},
        {"an event for every user", :all, false}
      ] do
    test "#{name} ends a stream whose link check now fails", %{http_port: port, agent: agent} do
      live = events(port, [link_header()])
      Agent.update(agent, &Map.put(&1, :gone, true))
      keys = if unquote(keyed), do: [sha(@token)], else: []

      :ok =
        Platform.Invalidations.publish(
          ControlsGateway.Invalidations,
          "overlays",
          unquote(id),
          keys
        )

      closed = HttpClient.await(live, & &1.done)
      assert closed.done
      HttpClient.close(closed)
    end
  end

  test "an unavailable check after a link change keeps retrying until it settles", %{
    http_port: port,
    agent: agent
  } do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :down, true))
    keys = [sha(@token)]
    :ok = Platform.Invalidations.publish(ControlsGateway.Invalidations, "overlays", 7, keys)
    live = HttpClient.drain(live, 600)
    refute live.done

    update_overlay(agent, &(&1 |> Map.delete(:down) |> Map.put(:gone, true)))
    closed = HttpClient.await(live, & &1.done)
    assert closed.done
    HttpClient.close(closed)
  end

  test "a feed gap sends every open stream to re-check its link", %{
    http_port: port,
    agent: agent,
    responder: responder
  } do
    put_env(:stream_force_close_ms, 60_000)
    live = events(port, [link_header()])
    update_overlay(agent, &Map.put(&1, :gone, true))
    old = Platform.Nats.connection_pid(:gnat_rpc)
    Process.exit(old, :kill)
    eventually(fn -> Platform.Nats.connection_pid(:gnat_rpc) not in [nil, old] end)
    {:ok, _} = Gnat.sub(:gnat_rpc, responder, @resolve)
    closed = HttpClient.await(live, & &1.done)
    assert closed.done
    HttpClient.close(closed)
  end

  test "an offer of another kind gets no responders when only other kinds are open", %{
    http_port: port
  } do
    live = events(port, [link_header()])
    before = counter("Offer/NoResponders")

    {:ok, _} =
      Gnat.request(
        :gnat_jetstream,
        "overlays.premium.tts.7",
        Jason.encode!(%{event_id: "foreign"}),
        headers: [{"Nats-Msg-Id", "foreign"}]
      )

    eventually(fn -> counter("Offer/NoResponders") > before end, 10)
    HttpClient.close(live)
  end

  @tag overlay: @custom
  test "retired custom links cannot read documents or open streams", %{http_port: port} do
    assert %{status: 403} = HttpClient.request(port, "GET", "/o/doc", headers: [link_header()])
    assert %{status: 204} = HttpClient.request(port, "GET", "/o/events", headers: [link_header()])
  end

  @tag overlay: @songs
  test "only live streams report usage and a style change moves the next sample", %{
    http_port: port,
    agent: agent
  } do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.usage")
    HttpClient.request(port, "GET", "/o/doc", headers: [link_header()])
    refute_receive {:msg, %{topic: "overlays.usage"}}, 200
    live = events(port, [link_header()])
    glass = %{"user_id" => 7, "section" => "system", "kind" => "songqueue", "variant" => "glass"}
    assert usage_notice("opened") == Map.merge(glass, %{"event" => "opened", "seconds" => 0})

    update_overlay(agent, fn entry ->
      entry
      |> put_in([:document, "songs", "style"], "stripwide")
      |> put_in([:usage, :variant], "stripwide")
      |> Map.put(:revision, 4)
    end)

    check_now()
    live = HttpClient.await(live, &String.contains?(&1.body, "event: revision\ndata: 4\n\n"))
    signal_streams(:ping)
    assert %{"variant" => "stripwide", "seconds" => 15} = usage_notice("active")
    HttpClient.close(live)
    assert usage_notice("closed") == Map.merge(glass, %{"event" => "closed", "seconds" => 0})
  end

  test "shown reports once per overlay in the badge interval", %{http_port: port} do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.usage")
    assert %{status: 204} = post(port, "/o/shown", %{}, [link_header()])
    assert %{status: 204} = post(port, "/o/shown", %{}, [link_header()])

    assert %{"event" => "shown", "user_id" => 7, "kind" => "powered", "variant" => "-"} =
             usage_notice("shown")

    refute_receive {:msg, %{topic: "overlays.usage"}}, 200
  end

  defp usage_notice(event) do
    receive do
      {:msg, %{topic: "overlays.usage", body: body}} ->
        case Jason.decode!(body) do
          %{"event" => ^event} = notice -> notice
          _other -> usage_notice(event)
        end
    after
      5_000 -> flunk("no #{event} usage notice")
    end
  end

  @tag overlay: @songs
  test "a song overlay announces itself open, alive and closed, and gets song frames", %{
    http_port: port
  } do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.presence.7")
    live = events(port, [link_header()])
    open = presence_notice("open")
    assert open["template"] == "songqueue"
    assert presence_notice("alive")["session"] == open["session"]

    song = %{"current" => %{"id" => "t1", "title" => "Neon Tides"}, "up_next" => []}

    :ok =
      Gnat.pub(:gnat_jetstream, "overlays.state.7", Jason.encode!(%{type: "songs", data: song}))

    frame = "event: songs\ndata: " <> Jason.encode!(song) <> "\n\n"
    live = HttpClient.await(live, &String.contains?(&1.body, frame))

    HttpClient.close(live)
    assert presence_notice("closed")["session"] == open["session"]
  end

  test "concurrent reconnect signals announce one handoff", %{http_port: port} do
    put_env(:stream_force_close_ms, 300)
    live = events(port, [link_header()])
    signal_streams({:reconnect, 10, :rpc_down})
    signal_streams({:reconnect, 20, :chat_down})
    closed = HttpClient.await(live, & &1.done)
    assert length(Regex.scan(~r/event: reconnect\n/, closed.body)) == 1
    HttpClient.close(closed)
  end

  @tag overlay: @songs
  test "a template change sends the stream to reconnect", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.merge(&1, %{kind: "system", premium: false, document: @document}))
    check_now()
    live = HttpClient.await(live, &String.contains?(&1.body, "event: reconnect\n"))
    HttpClient.close(live)
  end

  test "events close when the overlay stops being allowed", %{http_port: port, agent: agent} do
    live = events(port, [link_header()])
    update_overlay(agent, &Map.merge(&1, %{kind: "custom", allowed: false, document: nil}))
    check_now()
    closed = HttpClient.await(live, & &1.done)
    assert closed.done
    HttpClient.close(closed)
  end

  @tag overlay: %{kind: "custom", allowed: false, document: nil}
  test "events end with no content when the overlay is not allowed", %{http_port: port} do
    assert %{status: 204, body: ""} =
             HttpClient.request(port, "GET", "/o/events", headers: [link_header()])
  end

  defp update_overlay(agent, fun) do
    Agent.update(agent, fun)
    Platform.Cache.clear(:overlay_resolve)
  end

  defp prepare(:planes, _agent), do: stop_supervised!(:gnat_jetstream)
  defp prepare(change, agent), do: update_overlay(agent, &Map.merge(&1, change))

  defp restore_env({key, {:ok, value}}), do: Application.put_env(:controls_gateway, key, value)
  defp restore_env({key, :error}), do: Application.delete_env(:controls_gateway, key)

  defp alert_data(id, nil), do: %{"event_id" => id}
  defp alert_data(id, expires_at), do: %{"event_id" => id, "expires_at" => expires_at}

  defp offer(kind, data, extra \\ %{}, opts \\ []) do
    Gnat.request(
      :gnat_jetstream,
      "overlays.session.7.#{kind}",
      offer_body(kind, data, extra),
      opts
    )
  end

  defp offer_body(kind, data, extra) do
    %{ack: @ack, kind: kind, data: data, delivered: 1}
    |> Map.merge(extra)
    |> Jason.encode!()
  end

  defp publish_alert(event_id) do
    {:ok, %{body: reply}} =
      Gnat.request(
        :gnat_jetstream,
        "overlays.standard.powered.7",
        Jason.encode!(%{event_id: event_id}),
        headers: [{"Nats-Msg-Id", event_id}]
      )

    %{"seq" => seq} = Jason.decode!(reply)
    seq
  end

  defp post(port, path, body, headers) do
    HttpClient.request(port, "POST", path,
      headers: [{"content-type", "application/json"} | headers],
      body: Jason.encode!(body)
    )
  end

  defp reopen(port, link, attempts \\ 40) do
    client =
      port
      |> HttpClient.open("GET", "/o/events", headers: [link])
      |> HttpClient.await(&(String.contains?(&1.body, ": ping\n\n") or &1.done))

    cond do
      not client.done ->
        client

      attempts == 0 ->
        flunk("events did not reopen")

      true ->
        HttpClient.close(client)
        Process.sleep(100)
        reopen(port, link, attempts - 1)
    end
  end

  defp presence_notice(state) do
    receive do
      {:msg, %{topic: "overlays.presence.7", body: body}} ->
        case Jason.decode!(body) do
          %{"state" => ^state} = notice -> notice
          _other -> presence_notice(state)
        end
    after
      5_000 -> flunk("no #{state} presence notice")
    end
  end

  defp check_now, do: signal_streams(:check)

  defp signal_streams(message) do
    pids = Registry.select(ControlsGateway.Connections, [{{:_, :"$1", :_}, [], [:"$1"]}])
    Enum.each(pids, &send(&1, message))
  end

  defp events(port, headers) do
    response =
      port
      |> HttpClient.open("GET", "/o/events", headers: headers)
      |> HttpClient.await(&String.contains?(&1.body, ": ping\n\n"))

    assert %{status: 200, headers: %{"content-type" => "text/event-stream"}, done: false} =
             response

    assert [_, retry_ms] = Regex.run(~r/\Aretry: (\d+)\n: ping\n\n/, response.body)
    assert String.to_integer(retry_ms) in 1_000..3_000
    response
  end

  defp doc_reason(port, headers) do
    assert %{status: 403, body: body} =
             HttpClient.request(port, "GET", "/o/doc", headers: headers)

    Jason.decode!(body)["reason"]
  end

  defp link_header(token \\ @token), do: {"authorization", "Bearer " <> token}

  defp signed(claims) do
    key = Application.get_env(:controls_gateway, :overlay_cookie_key)
    payload = claims |> Jason.encode!() |> Base.url_encode64(padding: false)
    mac = :crypto.mac(:hmac, :sha256, key, payload) |> Base.url_encode64(padding: false)
    {"cookie", "bb_o=" <> payload <> "." <> mac}
  end

  defp respond(agent) do
    receive do
      {:msg, %{reply_to: reply, body: body}} ->
        payload = response(Jason.decode!(body), Agent.get(agent, & &1))
        :ok = Gnat.pub(:gnat_rpc, reply, Jason.encode!(payload))
        respond(agent)
    end
  end

  defp response(%{"token_hash" => hash}, overlay) do
    cond do
      unavailable?(hash, overlay) -> %{error: "projection down", code: "unavailable"}
      known?(hash, overlay) -> reject_nil(overlay)
      true -> %{error: "overlay not found", code: "not_found"}
    end
  end

  defp unavailable?(hash, overlay), do: hash == sha(@broken) or Map.has_key?(overlay, :down)
  defp known?(hash, overlay), do: hash == sha(@token) and live?(overlay)
  defp live?(overlay), do: not Map.has_key?(overlay, :gone)

  defp reject_nil(overlay), do: Map.reject(overlay, fn {_key, value} -> is_nil(value) end)

  defp sha(token), do: :crypto.hash(:sha256, token) |> Base.encode16(case: :lower)
end
