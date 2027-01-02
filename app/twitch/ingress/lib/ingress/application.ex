# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Application do
  use Application

  alias Ingress.{Config, Subjects, TrialConduit}
  alias Ingress.Config.Admin, as: AdminConfig
  alias Ingress.Nats.Connections
  alias Platform.Invalidations

  @admin_queue "twitch-ingress-admin"

  @impl true
  def start(_type, _args) do
    :ok = Platform.LogFormatter.install(Ingress)

    Platform.Startup.start_link(
      name: Ingress.Supervisor,
      enabled: Application.get_env(:ingress, :server, true),
      base: fn -> [] end,
      service: &server_children/0,
      install: &Config.install_hot_path/0,
      uninstall: &Config.uninstall_hot_path/0
    )
  end

  @impl true
  def prep_stop(state),
    do:
      Platform.Startup.prep_stop(
        state,
        Application.get_env(:ingress, :server, true),
        &Ingress.Drain.run/0
      )

  @impl true
  def stop(_state), do: Platform.Startup.stop(&Config.uninstall_hot_path/0)

  defp server_children do
    base_children() ++
      trial_children() ++
      control_children() ++
      [Ingress.Bootstrapper, status_listener()]
  end

  defp base_children do
    [
      # Before Horde: a singleton placed here calls Twitch through it.
      Ingress.Twitch.AppToken,
      {Cluster.Supervisor, [Config.cluster_topologies(), [name: Ingress.ClusterSupervisor]]},
      {Horde.Registry, [name: Ingress.Registry, keys: :unique, members: :auto]},
      {Horde.DynamicSupervisor, shard_supervisor_options()},
      {Platform.Nats.SubscriptionRecovery, connections: [Connections.rpc(), Connections.bus()]},
      Platform.Nats.connection_child(:nats_connection, Connections.rpc(), Config.nats()),
      Platform.Nats.connection_child(:nats_bus_connection, Connections.bus(), Config.nats_bus()),
      # Never the bus connection here: it dials the hub, so leaf failback would recycle it forever as displaced.
      {Platform.Nats.LeafFailback, connections: [Connections.rpc()]},
      {Platform.Nats.HubFailback,
       connections: &Ingress.Nats.PublisherPool.hub_failback_connections/0,
       probe_settings: Platform.Nats.HubFailback.local_probe_settings(hd(Config.nats_bus()))},
      Ingress.Metrics,
      # Must start before the Dispatcher and Squash, which publish through it.
      Ingress.Nats.PublisherPool,
      invalidated_cache_child(
        [name: Ingress.Invalidations, plane: Connections.rpc()],
        scope: Invalidations.scope(:status)
      ),
      Ingress.ChatPresence,
      Ingress.ChatFork.Publisher,
      Platform.Nats.consumer_child(
        :chat_presence_consumer,
        Connections.bus(),
        Ingress.ChatPresence.Feed,
        [%{topic: Ingress.ChatPresence.subject()}]
      ),
      Ingress.Squash.Pool,
      Ingress.Dispatcher.Supervisor
    ]
  end

  @doc false
  def invalidated_cache_child(feed_opts, cache_opts) do
    cache_opts = Keyword.put(cache_opts, :feed, Keyword.fetch!(feed_opts, :name))
    children = [{Platform.Invalidations, feed_opts}, {Ingress.BroadcasterCache, cache_opts}]

    %{
      id: Ingress.BroadcasterCache.Supervisor,
      type: :supervisor,
      start: {Supervisor, :start_link, [children, [strategy: :rest_for_one]]}
    }
  end

  @doc false
  def shard_supervisor_options do
    [
      name: Ingress.ShardSupervisor,
      strategy: :one_for_one,
      members: :auto,
      # :active drops events by restarting sockets on membership changes.
      process_redistribution: :passive,
      distribution_strategy: Ingress.ShardDistribution,
      # Different CRDT availability views can route a start back and forth.
      # Horde starts locally when this finite forwarding budget is exhausted.
      proxy_message_ttl: 5,
      delta_crdt_options: [sync_interval: 2_000]
    ]
  end

  defp trial_children do
    [
      Ingress.TrialValkey,
      Ingress.TrialMembership,
      Ingress.AutomodTrialLane,
      Ingress.TrialAdmission.Pool
    ] ++
      Enum.map(TrialConduit.slots(), &{Ingress.TrialReceiver, slot: &1}) ++
      trial_consumers()
  end

  defp trial_consumers do
    [
      Platform.Nats.consumer_child(
        :trial_user_changed_consumer,
        Connections.bus(),
        Ingress.TrialUserChanged,
        [%{topic: Subjects.users_changed()}]
      ),
      rpc_consumer_child(
        :trial_list_consumer,
        Ingress.TrialListRpc,
        Subjects.trials_list(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(
        :trial_add_consumer,
        Ingress.TrialAddRpc,
        Subjects.trials_add(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(
        :trial_remove_consumer,
        Ingress.TrialRemoveRpc,
        Subjects.trials_remove(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(
        :trial_set_enabled_consumer,
        Ingress.TrialSetEnabledRpc,
        Subjects.trials_set_enabled(),
        queue_group: @admin_queue
      )
    ]
  end

  defp control_children do
    [
      rpc_consumer_child(:admin_consumer, Ingress.AdminRpc, AdminConfig.admin_subject(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(:scale_consumer, Ingress.ScaleRpc, AdminConfig.scale_subject(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(
        :autoscale_consumer,
        Ingress.AutoscaleRpc,
        AdminConfig.autoscale_subject(),
        queue_group: @admin_queue
      ),
      rpc_consumer_child(:health_consumer, Ingress.HealthRpc, AdminConfig.rpc_health_subject(),
        queue_group: @admin_queue
      )
    ]
  end

  @doc false
  def status_listener do
    port = String.to_integer(System.get_env("STATUS_PORT", "8080"))
    base = [name: :ingress_status, plug: Ingress.StatusPlug, port: port, num_acceptors: 2]

    case Platform.Cowboy.Server.tls_from_env() do
      [] -> {Platform.Cowboy.Server, [{:scheme, :http} | base]}
      tls -> {Platform.Cowboy.Server, [{:scheme, :https} | tls] ++ base}
    end
  end

  defp rpc_consumer_child(id, module, topic, opts) do
    consumer_topics_child(id, module, Ingress.Rpc.subjects(topic), opts)
  end

  defp consumer_topics_child(id, module, topics, opts) do
    subscriptions = Enum.map(topics, &Enum.into(opts, %{topic: &1}))

    Platform.Nats.consumer_child(id, Connections.rpc(), module, subscriptions)
  end
end
