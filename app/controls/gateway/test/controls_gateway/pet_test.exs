# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.PetTest do
  use ControlsGateway.IntegrationCase, async: false

  import ControlsGateway.TestSupport.Await

  alias ControlsGateway.Overlays
  alias ControlsGateway.Pet
  alias ControlsGateway.Pet.{Awake, Clicks}
  alias ControlsGateway.TestSupport.{HttpClient, Streams}
  alias Gnat.Jetstream.API.Stream, as: JetStream

  @moduletag :tmp_dir
  @moduletag jetstream: true

  @resolve "rpc.internal.projector.overlays.resolve"
  @viewer_check "rpc.outgress.extension.viewer"
  @receipt_check "rpc.outgress.extension.receipt"
  @refused %{error: "extension token refused", code: "forbidden"}
  @no_secret %{error: "no extension secret configured", code: "unavailable"}
  @pet_link Base.url_encode64(:binary.copy(<<81>>, 32), padding: false)
  @chat_link Base.url_encode64(:binary.copy(<<82>>, 32), padding: false)
  @at "2026-12-14T10:00:00Z"
  @menu "../../../overlays/pet-menu.json" |> File.read!() |> Jason.decode!()
  @languages "../../../web/twitch-extension/src/locales.json"
             |> File.read!()
             |> Jason.decode!()
             |> Map.keys()

  setup do
    put_env(:overlay_cookie_key, :crypto.strong_rand_bytes(32))
    put_env(:overlay_check_ms, 600_000)
    put_env(:pet_tally_ms, 100)

    Streams.provision(30_000_000_000)
    Enum.each(Pet.children() ++ Overlays.children(), &start_supervised!/1)

    state = %{settings: %{}, premium: false, allowed: true, pet: true, down: false}
    agent = start_supervised!({Agent, fn -> state end})
    serve(@resolve, fn body -> resolve(Agent.get(agent, & &1), body) end)
    {:ok, viewer_check} = serve(@viewer_check, &checked/1)
    {:ok, _} = serve(@receipt_check, &checked/1)
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "chat.presence.*")
    %{agent: agent, viewer_check: viewer_check}
  end

  test "only a viewer whose token outgress accepts is let in", %{http_port: port} do
    [{_name, "Bearer " <> accepted}] = viewer()

    refused = [
      {"no token", []},
      {"another scheme", [{"authorization", "Basic " <> accepted}]},
      {"garbage", bearer("a.b")},
      {"refused by outgress", bearer(token(@refused))}
    ]

    for {name, headers} <- refused,
        {method, path} <- [{"GET", "/pet"}, {"POST", "/pet/act"}, {"POST", "/pet/bits"}] do
      response = HttpClient.request(port, method, path, headers: headers)
      assert {name, response.status, response.body} == {name, 401, ~s({"error":"token"})}
    end

    assert Pet.Extension.viewer(<<255>> <> ".b.c") == {:error, :token}
  end

  test "a bad receipt is refused before anything is queued", %{http_port: port} do
    wake()

    refused = [
      {"refused by outgress", token(@refused)},
      {"garbage", "receipt"},
      {"not text", 7},
      {"unknown snack", receipt(%{sku: "soup"})}
    ]

    for {name, receipt} <- refused do
      assert {name, bits(port, receipt).status} == {name, 400}
    end

    assert Streams.stored(:standard) == 0
  end

  test "what outgress cannot check answers 503", %{http_port: port, viewer_check: viewer_check} do
    no_secret = HttpClient.request(port, "GET", "/pet", headers: bearer(token(@no_secret)))
    receipt = bits(port, token(@no_secret))
    :ok = Gnat.unsub(:gnat_rpc, viewer_check)
    no_outgress = HttpClient.request(port, "GET", "/pet", headers: viewer())

    for response <- [no_secret, receipt, no_outgress] do
      assert {response.status, response.body} == {503, ~s({"error":"unavailable"})}
    end

    assert Streams.stored(:standard) == 0
  end

  test "the pet is read with its defaults and follows its open page", %{http_port: port} do
    asleep = HttpClient.request(port, "GET", "/pet", headers: viewer())
    {drawn, pet} = Map.split(Jason.decode!(asleep.body), ["picture", "touch", "acts", "snacks"])

    assert pet == %{"name" => "Bagel", "awake" => false, "clicks" => true, "bits" => true}
    assert drawn["picture"] =~ "/corgi-own.webp"
    assert asleep.headers["access-control-allow-origin"] == "*"
    wake()
    assert awake?(port)
    presence("closed")
    eventually(fn -> not awake?(port) end)
  end

  test "the card holds the whole menu in every language of the extension", %{http_port: port} do
    for language <- @languages do
      card = card(port, language)
      shown = [card["touch"] | card["acts"] ++ card["snacks"]]
      listed = [@menu["touch"] | @menu["acts"] ++ @menu["snacks"]]

      assert Enum.map(shown, &Map.delete(&1, "picture")) ==
               Enum.map(listed, &spoken(&1, language))
    end

    assert card(port, "xx") == card(port, "en")
  end

  test "every picture on the card can be loaded", %{http_port: port} do
    card = card(port, "en")

    for %{"picture" => picture} <- [card, card["touch"] | card["acts"] ++ card["snacks"]] do
      response = HttpClient.request(port, "GET", picture)
      assert {picture, response.status} == {picture, 200}
      assert response.headers["content-type"] == "image/webp"
    end
  end

  test "preflight and methods", %{http_port: port} do
    for path <- ["/pet", "/pet/act", "/pet/bits"] do
      assert %{status: 204, headers: headers} = HttpClient.request(port, "OPTIONS", path)
      assert headers["access-control-allow-origin"] == "*"
      assert headers["access-control-allow-headers"] == "authorization, content-type"
    end

    assert %{status: 405} = HttpClient.request(port, "GET", "/pet/act", headers: viewer())
  end

  test "an act is refused while asleep, then waits between two of a viewer", %{http_port: port} do
    assert act(port, "ball").status == 409
    wake()
    assert act(port, "ball").status == 204

    second = act(port, "ball")
    assert second.status == 429
    assert %{"wait" => wait} = Jason.decode!(second.body)
    assert wait in 1..20

    assert act(port, "ball", viewer("U2")).status == 204
    assert act(port, "dance").status == 400
  end

  for {name, change, status, error} <- [
        {"clicks switched off", %{settings: %{"clicks" => false}}, 403, "off"},
        {"a channel without a pet", %{pet: false}, 404, "no_pet"},
        {"a channel outside the alpha", %{allowed: false}, 404, "no_pet"},
        {"a failed lookup", %{down: true}, 503, "unavailable"}
      ] do
    test "#{name} answers #{status}", %{http_port: port, agent: agent} do
      update(agent, unquote(Macro.escape(change)))
      wake()
      response = act(port, "pat")

      assert {response.status, Jason.decode!(response.body)} ==
               {unquote(status), %{"error" => unquote(error)}}
    end
  end

  test "500 clicks make one frame" do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.state.7")
    for _ <- 1..500, do: Clicks.add(7, %{act: "pat"})

    assert_receive {:msg, %{topic: "overlays.state.7", body: body}}, 2_000

    assert Jason.decode!(body) == %{
             "type" => "pet",
             "data" => %{"acts" => [%{"act" => "pat", "count" => 500}]}
           }

    refute_receive {:msg, %{topic: "overlays.state.7"}}, 300
  end

  test "a click reaches the open page as a pet frame", %{http_port: port} do
    live = events(port, @pet_link)
    eventually(fn -> Awake.awake?(7) end)
    assert act(port, "bagel").status == 204
    live = HttpClient.await(live, &(acts(&1) != []))
    assert acts(live) == [%{"act" => "snack", "snack" => "bagel"}]
    HttpClient.close(live)
  end

  test "a snack is stored once, named and shown as an alert", %{http_port: port} do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.standard.pet.7")
    live = events(port, @pet_link)
    eventually(fn -> Awake.awake?(7) end)
    receipt = receipt()

    assert bits(port, receipt).status == 204
    assert_receive {:msg, %{topic: "overlays.standard.pet.7", headers: headers}}, 2_000
    assert {"nats-msg-id", "tx-1"} in headers
    live = HttpClient.await_alerts(live, 1)

    assert [%{"event_id" => "tx-1", "kind" => "pet", "data" => data}] = HttpClient.alerts(live)

    assert data == %{
             "act" => "snack",
             "snack" => "cupcake",
             "bits" => 100,
             "by" => "Moonbeam",
             "event_id" => "tx-1"
           }

    assert bits(port, receipt).status == 204
    assert Streams.stored(:standard) == 1
    HttpClient.close(live)
  end

  test "a premium channel queues on the premium stream", %{http_port: port, agent: agent} do
    update(agent, %{premium: true})
    wake()
    assert bits(port, receipt()).status == 204
    assert Streams.stored(:premium) == 1
  end

  test "a receipt without a name still publishes the snack", %{http_port: port} do
    {:ok, _} = Gnat.sub(:gnat_jetstream, self(), "overlays.standard.pet.7")
    wake()
    assert bits(port, token(%{transaction_id: "tx-1", sku: "cupcake"})).status == 204
    assert_receive {:msg, %{topic: "overlays.standard.pet.7", body: body}}, 2_000
    refute Map.has_key?(Jason.decode!(body), "by")
  end

  test "Bits already used are kept while the pet sleeps or Bits are off", %{
    http_port: port,
    agent: agent
  } do
    update(agent, %{settings: %{"bits" => false}})
    refute Awake.awake?(7)
    assert bits(port, receipt()).status == 204
    assert Streams.stored(:standard) == 1

    live = events(port, @pet_link)
    live = HttpClient.await_alerts(live, 1)
    assert [%{"event_id" => "tx-1"}] = HttpClient.alerts(live)
    HttpClient.close(live)
  end

  test "a receipt for a channel without a pet answers 404", %{http_port: port, agent: agent} do
    update(agent, %{pet: false})
    assert bits(port, receipt()).status == 404
    assert Streams.stored(:standard) == 0
  end

  test "a refused publish ack answers 503", %{http_port: port} do
    :ok = JetStream.delete(:gnat_jetstream, "OVERLAYS_STANDARD")

    {:ok, _} =
      JetStream.create(:gnat_jetstream, %JetStream{
        name: "OVERLAYS_STANDARD",
        subjects: ["overlays.standard.>"],
        storage: :memory,
        max_msgs: 1,
        discard: :new
      })

    {:ok, _} = Gnat.request(:gnat_jetstream, "overlays.standard.full.7", "{}")
    wake()
    response = bits(port, receipt())
    assert {response.status, response.body} == {503, ~s({"error":"unavailable"})}
  end

  test "chat words and cheers reach the pet page as acts and never as chat", %{
    http_port: port,
    agent: agent
  } do
    update(agent, %{settings: %{"name" => "Crumb"}})
    live = events(port, @pet_link)
    lease()

    cases = [
      {"1", "feed bagel", %{}, %{"act" => "snack", "snack" => "bagel"}},
      {"2", "  BOOP the Crumb  ", %{}, %{"act" => "pat"}},
      {"3", "pet crumb", %{}, %{"act" => "pat"}},
      {"3", "pet crumb", %{}, nil},
      {"4", "feed bagel please", %{}, nil},
      {"5", "feed", %{}, nil},
      {"6", "Cheer150 gg", %{bits: 150}, cheer("cupcake", 150)},
      {"6", "Cheer10 gg", %{bits: 10}, cheer("bagel", 10)},
      {"7", "pet the bagel", %{}, %{"act" => "pat"}}
    ]

    Enum.each(cases, fn {user, text, extra, _} -> say(user, text, extra) end)
    expected = for {_, _, _, act} when act != nil <- cases, do: act
    live = HttpClient.await(live, &(length(acts(&1)) == length(expected)))

    assert acts(live) == expected
    refute live.body =~ "event: chat"
    refute live.body =~ "feed bagel"
    HttpClient.close(live)
  end

  test "a chatbox on the same channel still gets the facts unchanged", %{http_port: port} do
    pet = events(port, @pet_link)
    chatbox = events(port, @chat_link)
    lease()
    fact = say("1", "feed bagel")

    chatbox = HttpClient.await(chatbox, &String.contains?(&1.body, "event: chat\n"))
    pet = HttpClient.await(pet, &(acts(&1) != []))

    assert chatbox.body =~ ~s(event: chat\ndata: {"items":[#{fact}]}\n\n)
    refute chatbox.body =~ "event: pet"
    refute pet.body =~ "event: chat"
    HttpClient.close(pet)
    HttpClient.close(chatbox)
  end

  test "a channel that turned chat and Bits off is not leased", %{http_port: port, agent: agent} do
    update(agent, %{settings: %{"chat" => false, "bits" => false}})
    live = events(port, @pet_link)
    refute ["7"] in leases(300)
    HttpClient.close(live)
  end

  defp resolve(%{down: true}, _body), do: %{code: "unavailable"}

  defp resolve(state, %{"token_hash" => hash}) do
    if hash == sha(@chat_link),
      do: overlay(state, "chatbox", %{}),
      else: overlay(state, "pet", state.settings)
  end

  defp resolve(%{pet: true} = state, %{"user_id" => "7", "template" => "pet"}),
    do: overlay(state, "pet", state.settings)

  defp resolve(_state, _body), do: %{code: "not_found"}

  defp overlay(state, template, settings) do
    %{
      user_id: 7,
      overlay_id: 11,
      kind: "system",
      template: template,
      revision: 1,
      generation: 1,
      allowed: state.allowed,
      premium: state.premium,
      usage: %{section: "system", kind: template, variant: "-"},
      document: %{
        kind: "system",
        template: template,
        widget: %{kind: template, settings: settings}
      }
    }
  end

  # The stand-in outgress answers with what the middle part of a token holds.
  defp checked(%{"token" => token}) do
    [_header, answer, _signature] = String.split(token, ".")
    answer |> Base.url_decode64!(padding: false) |> Jason.decode!()
  end

  defp token(answer),
    do: "h." <> Base.url_encode64(Jason.encode!(answer), padding: false) <> ".s"

  defp serve(subject, reply) do
    responder = start_supervised!({Task, fn -> respond(reply) end}, id: subject)
    {:ok, _} = Gnat.sub(:gnat_rpc, responder, subject)
  end

  defp respond(reply) do
    receive do
      {:msg, %{reply_to: to, body: body}} ->
        :ok = Gnat.pub(:gnat_rpc, to, Jason.encode!(reply.(Jason.decode!(body))))
        respond(reply)
    end
  end

  defp update(agent, change), do: Agent.update(agent, &Map.merge(&1, change))

  defp presence(state) do
    body = Jason.encode!(%{template: "pet", session: "s1", state: state})
    :ok = Gnat.pub(:gnat_jetstream, "overlays.presence.7", body)
  end

  defp wake do
    eventually(fn ->
      presence("open")
      Awake.awake?(7)
    end)
  end

  defp awake?(port), do: card(port, "en")["awake"]

  defp card(port, language) do
    response = HttpClient.request(port, "GET", "/pet?language=" <> language, headers: viewer())
    Jason.decode!(response.body)
  end

  defp spoken(item, language) do
    Map.new(Map.drop(item, ["act", "bits"]), fn
      {key, %{^language => words}} -> {key, String.replace(words, "{name}", "Bagel")}
      plain -> plain
    end)
  end

  defp events(port, token) do
    live =
      port
      |> HttpClient.open("GET", "/o/events", headers: [{"authorization", "Bearer " <> token}])
      |> HttpClient.await(&String.contains?(&1.body, "event: ready\n"))

    assert %{status: 200, done: false} = live
    live
  end

  defp acts(live) do
    ~r/event: pet\ndata: (.*)\n\n/
    |> Regex.scan(live.body, capture: :all_but_first)
    |> Enum.flat_map(fn [json] -> Jason.decode!(json)["acts"] end)
  end

  defp lease do
    receive do
      {:msg, %{topic: "chat.presence." <> _, body: body}} ->
        if Jason.decode!(body)["channels"] != ["7"], do: lease()
    after
      5_000 -> flunk("no chat lease")
    end
  end

  defp leases(wait_ms) do
    receive do
      {:msg, %{topic: "chat.presence." <> _, body: body}} ->
        [Jason.decode!(body)["channels"] | leases(wait_ms)]
    after
      wait_ms -> []
    end
  end

  defp say(user, text, extra \\ %{}) do
    id = "msg-#{System.unique_integer([:positive])}"

    fact =
      %{
        v: 1,
        channel: "7",
        event_id: "evt-" <> id,
        kind: "chat",
        id: id,
        at: @at,
        user: %{id: user, name: "Name", login: "login"},
        badges: [],
        message: %{text: text, parts: [%{t: "text", text: text}]}
      }
      |> Map.merge(extra)
      |> Jason.encode!()

    :ok = Gnat.pub(:gnat_jetstream, "chat.standard.7", fact)
    fact
  end

  defp cheer(snack, bits),
    do: %{"act" => "snack", "snack" => snack, "by" => "Name", "bits" => bits}

  defp act(port, act, headers \\ viewer()),
    do: post(port, "/pet/act", %{act: act}, headers)

  defp bits(port, receipt), do: post(port, "/pet/bits", %{receipt: receipt}, viewer())

  defp post(port, path, body, headers) do
    HttpClient.request(port, "POST", path,
      headers: [{"content-type", "application/json"} | headers],
      body: Jason.encode!(body)
    )
  end

  defp viewer(id \\ "U1"), do: bearer(token(%{channel_id: 7, viewer_id: id}))

  defp bearer(token), do: [{"authorization", "Bearer " <> token}]

  defp receipt(change \\ %{}) do
    token(Map.merge(%{transaction_id: "tx-1", sku: "cupcake", display_name: "Moonbeam"}, change))
  end

  defp sha(token), do: :crypto.hash(:sha256, token) |> Base.encode16(case: :lower)
end
