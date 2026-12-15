# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Subjects do
  @moduledoc """
  Core NATS subjects. Device identity is server-verified; never built from
  client input other than the device id carried in a verified token.
  """

  @spec device_evt(String.t()) :: String.t()
  def device_evt(device_id), do: "controls.device.#{device_id}.evt"

  @spec device_cmd(String.t()) :: String.t()
  def device_cmd(device_id), do: "controls.device.#{device_id}.cmd"

  @spec device_takeover(String.t()) :: String.t()
  def device_takeover(device_id), do: "controls.device.#{device_id}.takeover"

  @spec revoked(String.t()) :: String.t()
  def revoked(device_id), do: "controls.revoked.#{device_id}"

  @spec overlay_support(pos_integer(), pos_integer()) :: String.t()
  def overlay_support(user_id, overlay_id),
    do: "dev.overlay.source.#{user_id}.#{overlay_id}"

  @spec overlay_session(pos_integer(), String.t()) :: String.t()
  def overlay_session(user_id, kind), do: "overlays.session.#{user_id}.#{kind}"

  @spec overlay_settled(pos_integer()) :: String.t()
  def overlay_settled(user_id), do: "overlays.session.settled.#{user_id}"

  @spec tts_presence(pos_integer()) :: String.t()
  def tts_presence(user_id), do: "overlays.session.presence.#{user_id}"

  @spec overlay_state(pos_integer()) :: String.t()
  def overlay_state(user_id), do: "overlays.state.#{user_id}"

  @spec overlay_presence(pos_integer()) :: String.t()
  def overlay_presence(user_id), do: "overlays.presence.#{user_id}"

  @spec overlay_usage() :: String.t()
  def overlay_usage, do: "overlays.usage"

  @spec chat(:premium | :standard | :moderation, String.t()) :: String.t()
  def chat(lane, broadcaster_id), do: "chat.#{lane}.#{broadcaster_id}"

  @spec chat_presence(String.t()) :: String.t()
  def chat_presence(boot_id), do: "chat.presence.#{boot_id}"
end
