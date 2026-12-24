# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Protocol do
  alias ControlsGateway.Overlays.{Delivery, Handle, Tiers}
  alias Platform.Nats.Ack
  alias ControlsGateway.Powered.Page

  @path Path.expand("../../../../../../overlays/protocol.json", __DIR__)
  @external_resource @path
  @contract @path |> File.read!() |> Jason.decode!()
  @version @contract["version"]
  @heartbeat_ms @contract["heartbeat_ms"]
  @commands @contract["commands"]
  @state_frames @contract["feed"] -- ["chat"]
  @templates @contract["templates"]

  defmodule Alert do
    @enforce_keys [:event_id, :kind, :ack, :expires_at, :data]
    defstruct @enforce_keys

    @type t :: %__MODULE__{
            event_id: String.t(),
            kind: String.t(),
            ack: String.t(),
            expires_at: String.t(),
            data: map()
          }
  end

  @type event ::
          {:ready, map()}
          | :heartbeat
          | {:reconnect, non_neg_integer()}
          | {:revision, non_neg_integer()}
          | {:alert, Alert.t(), pos_integer()}

  def heartbeat_ms, do: @heartbeat_ms

  def template?(template), do: Map.has_key?(@templates, template)

  def state_frame(template), do: @templates[template]

  @spec encode(event()) :: iodata()
  def encode({:ready, state}), do: frame(:ready, ready_data(state))
  def encode(:heartbeat), do: frame(:heartbeat, System.system_time(:millisecond))
  def encode({:revision, revision}) when is_integer(revision), do: frame(:revision, revision)

  def encode({:reconnect, delay}) when is_integer(delay) and delay >= 0,
    do: ["event: reconnect\ndata: {\"after_ms\": ", Integer.to_string(delay), "}\n\n"]

  def encode({:alert, %Alert{} = alert, user_id}), do: alert_frame(alert, user_id)

  @spec offer(binary(), String.t()) :: {:ok, Alert.t()} | :other | :error
  def offer(body, expected) do
    case Jason.decode(body) do
      {:ok, %{"kind" => ^expected, "ack" => ack, "data" => %{} = data} = offer} ->
        with true <- Ack.subject?(ack, Tiers.consumers()),
             id when is_binary(id) and id != "" <- data["event_id"] do
          {:ok,
           %Alert{
             event_id: id,
             kind: expected,
             ack: ack,
             expires_at: expires_at(offer, data),
             data: data
           }}
        else
          _ -> :error
        end

      {:ok, %{"kind" => kind}} when is_binary(kind) and kind != expected ->
        :other

      _ ->
        :error
    end
  end

  @spec state(binary(), String.t()) :: {:ok, iodata()} | :other | :error
  def state(body, template) do
    expected = state_frame(template)

    case Jason.decode(body) do
      {:ok, %{"type" => type, "data" => %{} = data}} when type in @state_frames ->
        if type == expected, do: {:ok, frame(type, data)}, else: :other

      _ ->
        :error
    end
  end

  def pet(acts), do: frame("pet", %{acts: acts})

  def support(body) do
    case Jason.decode(body) do
      {:ok, %{"command" => command}} when command in @commands ->
        {:ok, frame(:support, %{command: command})}

      _ ->
        :error
    end
  end

  defp frame(name, data),
    do: ["event: ", to_string(name), "\ndata: ", Jason.encode_to_iodata!(data), "\n\n"]

  defp alert_frame(%Alert{event_id: event_id} = offer, user_id) do
    alert = %{
      event_id: event_id,
      kind: offer.kind,
      handle: Handle.sign(user_id, offer.ack),
      expires_at: offer.expires_at,
      data: offer.data
    }

    ["id: ", String.replace(event_id, ["\r", "\n", <<0>>], " "), "\n", frame(:alert, alert)]
  end

  defp expires_at(offer, data) do
    Enum.find([data["expires_at"], offer["expires_at"]], &timestamp?/1) ||
      Delivery.expires_at(DateTime.utc_now())
  end

  defp timestamp?(value) when is_binary(value),
    do: match?({:ok, _, _}, DateTime.from_iso8601(value))

  defp timestamp?(_), do: false

  defp ready_data(state) do
    %{
      protocol: @version,
      heartbeat_ms: @heartbeat_ms,
      now: System.system_time(:millisecond),
      key: overlay_key(state)
    }
    |> Map.merge(overlay_fields(state))
  end

  defp overlay_fields(%{kind: :tts}), do: %{}

  defp overlay_fields(%{kind: :overlay, revision: revision}),
    do: %{revision: revision, page_version: Page.version()}

  defp overlay_key(state) do
    :crypto.hash(:sha256, "#{state.kind}:#{state.user_id}:#{scope(state)}")
    |> binary_part(0, 9)
    |> Base.url_encode64(padding: false)
  end

  defp scope(%{kind: :tts}), do: "tts"
  defp scope(state), do: state.overlay_id
end
