# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Subjects do
  @moduledoc "NATS subjects ingress publishes or serves. Go consumers declare the same strings."

  def shard_up, do: "twitch.ingress.status.shard.up"
  def shard_bound, do: "twitch.ingress.status.shard.bound"
  def shard_down, do: "twitch.ingress.status.shard.down"

  def authz_granted, do: "twitch.ingress.status.authz.granted"
  def authz_revoked, do: "twitch.ingress.status.authz.revoked"
  def authz_subrevoked, do: "twitch.ingress.status.authz.subrevoked"
  def authz_user_update, do: "twitch.ingress.status.authz.user_update"
  def authz_bot_moderation, do: "twitch.ingress.status.authz.bot_moderation"

  def users_changed, do: "data.users.changed"

  def trials_list, do: "twitch.ingress.admin.trials.list"
  def trials_add, do: "twitch.ingress.admin.trials.add"
  def trials_remove, do: "twitch.ingress.admin.trials.remove"
  def trials_set_enabled, do: "twitch.ingress.admin.trials.set_enabled"
end
