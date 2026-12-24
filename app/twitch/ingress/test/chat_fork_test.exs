# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.ChatForkTest do
  use ExUnit.Case, async: false

  import Ingress.EnvCase

  alias Ingress.{ChatFork, ChatPresence, Pipeline}
  alias Ingress.TestSupport.NatsServer
  alias Platform.Sift

  @bus :gnat_bus
  @meta %{shard_id: 0, msg_id: "eventsub-1", ts: "2026-12-14T10:00:00Z"}
  @lanes %{"77" => :premium, "88" => :standard, "99" => :drop}

  setup context do
    port = NatsServer.start()
    settings = [%{host: "127.0.0.1", port: port}]
    start_supervised!(Platform.Nats.connection_child(@bus, @bus, settings, backoff_period: 100))
    assert eventually(fn -> Platform.Nats.connected?(@bus) end)

    start_supervised!(
      {ChatPresence, Map.get(context, :presence, lease_ms: 45_000, sweep_ms: 15_000)}
    )

    start_supervised!({ChatFork.Publisher, Map.get(context, :publisher, [])})
    start_supervised!(presence_feed())
    start_supervised!({Ingress.BroadcasterCache, [loader: &{:ok, Map.fetch!(@lanes, &1)}]})
    listen()
    :ok
  end

  defp presence_feed do
    Platform.Nats.consumer_child(:chat_presence_test, @bus, ChatPresence.Feed, [
      %{topic: ChatPresence.subject()}
    ])
  end

  defp listen do
    for subject <- ["chat.premium.*", "chat.standard.*", "chat.moderation.*"] do
      {:ok, _sid} = Platform.Nats.subscribe(@bus, self(), subject)
    end
  end

  defp announce(gateway, rev, channels) do
    body = Sift.encode!(%{v: 1, rev: rev, channels: channels})
    :ok = Platform.Nats.publish(@bus, "chat.presence." <> gateway, body)
  end

  defp watch(gateway, rev, channels) do
    announce(gateway, rev, channels)
    assert eventually(fn -> Enum.all?(channels, &ChatPresence.demanded?/1) end)
  end

  defp notification(type, event), do: %{"subscription" => %{"type" => type}, "event" => event}

  defp chat(channel, chatter, text, extra \\ %{}) do
    event =
      Map.merge(
        %{
          "broadcaster_user_id" => channel,
          "chatter_user_id" => chatter,
          "chatter_user_login" => "user#{chatter}",
          "chatter_user_name" => "User#{chatter}",
          "message_id" => "msg-#{chatter}",
          "message" => %{"text" => text}
        },
        extra
      )

    notification("channel.chat.message", event)
  end

  defp fact(subject) do
    assert_receive {:msg, %{topic: ^subject, body: body}}, 1_000
    Sift.decode!(body)
  end

  test "a channel without presence keeps its bot lane and gets no public fact" do
    assert {:publish, "twitch.ingress.event.premium", _} =
             Pipeline.route(chat("77", "5", "hi"), @meta)

    refute_receive {:msg, _}, 200
  end

  test "malformed chat stays out of the bot, trial and watched channel lanes" do
    watch("boot-a", 1, ["77"])

    for value <- [nil, false, 42, [], "bad", %{}, %{"text" => []}, %{"text" => 22}] do
      payload = chat("77", "5", "hello", %{"message" => value})
      assert :drop = Pipeline.route(payload, @meta)
      assert nil == Pipeline.trial_chat_input(payload, @meta, ~U[2026-12-14 10:00:00Z])
      assert :ok = ChatFork.chat(:premium, payload["event"], @meta)
    end

    refute_receive {:msg, _}, 200
  end

  test "invalid fragment boundaries suppress spans without losing the message" do
    watch("boot-a", 1, ["77"])
    emote = %{"type" => "emote", "text" => "Kappa", "emote" => %{"id" => "25"}}
    message = %{"text" => "Kappa", "fragments" => [nil, 42, %{"text" => []}, emote]}

    assert {:publish, _, body} =
             Pipeline.route(chat("77", "5", "Kappa", %{"message" => message}), @meta)

    refute Map.has_key?(body, :emotes)
    assert [%{"t" => "emote", "id" => "25"}] = fact("chat.premium.77")["message"]["parts"]
  end

  test "a watched channel gets the full chat fact on its tier subject" do
    watch("boot-a", 1, ["77"])

    fragments = [
      %{"type" => "text", "text" => "gg "},
      %{"type" => "emote", "text" => "Kappa", "emote" => %{"id" => "25"}}
    ]

    extra = %{
      "color" => "#123456",
      "badges" => [%{"set_id" => "subscriber", "id" => "12"}],
      "message" => %{"text" => "gg Kappa", "fragments" => fragments}
    }

    assert {:publish, _, _} = Pipeline.route(chat("77", "456", "gg Kappa", extra), @meta)

    assert fact("chat.premium.77") == %{
             "v" => 1,
             "channel" => "77",
             "event_id" => "eventsub-1",
             "kind" => "chat",
             "id" => "msg-456",
             "at" => "2026-12-14T10:00:00Z",
             "user" => %{
               "id" => "456",
               "name" => "User456",
               "login" => "user456",
               "color" => "#123456"
             },
             "badges" => ["subscriber"],
             "message" => %{
               "text" => "gg Kappa",
               "parts" => [
                 %{"t" => "text", "text" => "gg "},
                 %{"t" => "emote", "id" => "25", "text" => "Kappa"}
               ]
             }
           }
  end

  test "a cheer carries its bits on the chat fact and other messages leave the key out" do
    watch("boot-a", 1, ["77"])

    cases = [
      {%{"cheer" => %{"bits" => 100}}, {:ok, 100}},
      {%{"cheer" => nil}, :error},
      {%{}, :error}
    ]

    for {extra, expected} <- cases do
      Pipeline.route(chat("77", "5", "gg", extra), @meta)
      assert Map.fetch(fact("chat.premium.77"), "bits") == expected
    end
  end

  test "every chatter forks before squash folds identical lines" do
    start_supervised!({Ingress.Squash, [window_ms: 10_000, sweep_ms: 10_000]})
    watch("boot-a", 1, ["88"])

    routed = Enum.map(["1", "2"], &Pipeline.route(chat("88", &1, "gg"), @meta))
    assert [{:publish, "twitch.ingress.event.standard", _}, :squash] = routed

    assert [
             %{"id" => "msg-1", "message" => %{"parts" => [%{"t" => "text", "text" => "gg"}]}},
             %{"id" => "msg-2"}
           ] = [fact("chat.standard.88"), fact("chat.standard.88")]
  end

  test "bot promotion stays premium while the public fact keeps the broadcaster tier" do
    put_env(special_user_ids: MapSet.new(["1001"]))
    watch("boot-a", 1, ["88"])

    routed = [
      Pipeline.route(chat("88", "1001", "hello"), @meta),
      Pipeline.route(chat("88", "5", "!points"), @meta)
    ]

    assert [
             {:publish, "twitch.ingress.event.premium", %{lane: :premium}},
             {:publish, "twitch.ingress.event.standard", %{lane: :standard}}
           ] = routed

    assert [%{"user" => %{"id" => "1001"}}, %{"message" => %{"text" => "!points"}}] =
             [fact("chat.standard.88"), fact("chat.standard.88")]

    refute_receive {:msg, %{topic: "chat.premium.88"}}, 100
  end

  test "trial, oversized and dropped messages never reach the public subjects" do
    watch("boot-a", 1, ["77", "99"])
    trial = Map.merge(@meta, %{origin: :trial, trial_generation: 3})

    routed = [
      Pipeline.route(chat("77", "5", "!hi"), trial),
      Pipeline.route(chat("77", "5", String.duplicate("a", 5_000)), @meta),
      Pipeline.route(chat("99", "5", "hi"), @meta)
    ]

    assert [{:publish, _, %{origin: "trial"}}, :oversized, :drop] = routed
    refute_receive {:msg, _}, 200
  end

  @removals [
    {"channel.chat.message_delete", %{"message_id" => "msg-9", "target_user_id" => "456"},
     %{"kind" => "message_deleted", "id" => "msg-9"}},
    {"channel.chat.clear_user_messages", %{"target_user_id" => "456"},
     %{"kind" => "user_cleared", "user" => %{"id" => "456"}}},
    {"channel.chat.clear", %{}, %{"kind" => "chat_cleared"}}
  ]

  defp removal(type, fields, channel),
    do: notification(type, Map.put(fields, "broadcaster_user_id", channel))

  test "native removals go only to the moderation subject, never to a bot lane" do
    watch("boot-a", 1, ["77"])

    for {type, fields, expected} <- @removals do
      assert :fork == Pipeline.route(removal(type, fields, "77"), @meta)

      base = %{"v" => 1, "channel" => "77", "event_id" => "eventsub-1", "at" => @meta.ts}
      assert fact("chat.moderation.77") == Map.merge(base, expected)
    end
  end

  test "removals for unwatched, dropped or trial channels publish nothing" do
    watch("boot-a", 1, ["77", "99"])
    trial = Map.merge(@meta, %{origin: :trial, trial_generation: 3})

    routed =
      for {type, fields, _expected} <- @removals,
          {channel, meta} <- [{"88", @meta}, {"99", @meta}, {"77", trial}] do
        Pipeline.route(removal(type, fields, channel), meta)
      end

    assert Enum.uniq(routed) == [:fork]
    refute_receive {:msg, _}, 200
  end

  test "a removal follows the message it targets" do
    watch("boot-a", 1, ["88"])
    {type, fields, _expected} = hd(@removals)

    Pipeline.route(chat("88", "9", "oops", %{"message_id" => "msg-9"}), @meta)
    Pipeline.route(removal(type, fields, "88"), @meta)

    assert_receive {:msg, %{topic: first}}, 1_000
    assert_receive {:msg, %{topic: second}}, 1_000
    assert [first, second] == ["chat.standard.88", "chat.moderation.88"]
  end

  @tag publisher: [fresh_ms: 100]
  test "a stalled publisher never holds the bot lane and drops facts past their freshness" do
    watch("boot-a", 1, ["77"])
    :ok = :sys.suspend(ChatFork.Publisher)

    assert {:publish, "twitch.ingress.event.premium", _} =
             Pipeline.route(chat("77", "1", "old"), @meta)

    Process.sleep(250)
    :ok = :sys.resume(ChatFork.Publisher)
    assert {:publish, _, _} = Pipeline.route(chat("77", "2", "new"), @meta)

    assert %{"id" => "msg-2"} = fact("chat.premium.77")
    refute_receive {:msg, _}, 100
  end

  test "a burst larger than one batch arrives complete and in order" do
    watch("boot-a", 1, ["77"])
    chatters = Enum.map(1..600, &Integer.to_string/1)

    Enum.each(chatters, &Pipeline.route(chat("77", &1, "!line #{&1}"), @meta))

    assert Enum.map(chatters, fn _ -> fact("chat.premium.77")["user"]["id"] end) == chatters
  end

  test "a full set replaces the gateway's channels and stale revisions are ignored" do
    watch("boot-a", 2, ["77"])
    announce("boot-a", 1, [])
    watch("boot-b", 1, ["88"])
    Process.sleep(50)
    assert ChatPresence.demanded?("77")

    announce("boot-a", 3, ["88"])
    assert eventually(fn -> not ChatPresence.demanded?("77") end)

    announce("boot-b", 2, [])
    Process.sleep(50)
    assert ChatPresence.demanded?("88")
  end

  test "malformed presence is ignored" do
    for body <- [
          %{v: 2, rev: 1, channels: ["77"]},
          %{v: 1, rev: 0, channels: ["77"]},
          %{v: 1, rev: 1, channels: ["chat.>"]},
          %{v: 1, rev: 1, channels: [77]}
        ] do
      :ok = Platform.Nats.publish(@bus, "chat.presence.boot-x", Sift.encode!(body))
    end

    :ok = Platform.Nats.publish(@bus, "chat.presence.boot-x", "garbage")
    watch("boot-y", 1, ["88"])
    refute ChatPresence.demanded?("77")
  end

  @tag presence: [lease_ms: 200, sweep_ms: 1000]
  test "a lease cannot revive stale demand after a mailbox stall" do
    :ok = :sys.suspend(ChatPresence)
    body = Sift.encode!(%{v: 1, rev: 1, channels: ["77"]})
    :ok = ChatPresence.renew("chat.presence.boot-a", body)
    Process.sleep(300)
    :ok = :sys.resume(ChatPresence)
    watch("boot-b", 1, ["88"])
    refute ChatPresence.demanded?("77")
  end

  @tag presence: [lease_ms: 150, sweep_ms: 50]
  test "an unrenewed lease expires and a renewal extends it" do
    watch("boot-a", 1, ["77"])
    Process.sleep(100)
    watch("boot-a", 2, ["77"])
    Process.sleep(100)
    assert ChatPresence.demanded?("77")
    assert eventually(fn -> not ChatPresence.demanded?("77") end, 30)
  end

  test "presence and the fork resume after the bus connection reconnects" do
    old = Process.whereis(@bus)
    Process.exit(old, :kill)
    assert eventually(fn -> Process.whereis(@bus) not in [nil, old] end, 500)

    assert eventually(
             fn ->
               announce("boot-c", 1, ["77"])
               eventually(fn -> ChatPresence.demanded?("77") end, 5)
             end,
             500
           )

    listen()
    assert {:publish, _, _} = Pipeline.route(chat("77", "5", "back"), @meta)
    assert %{"message" => %{"text" => "back"}} = fact("chat.premium.77")
  end
end
