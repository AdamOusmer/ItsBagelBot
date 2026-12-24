# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Ingress.Nats do
  alias Ingress.{Metrics, Nats.Connections, Nats.Publisher, Trace}
  alias Platform.Sift

  @connection Connections.bus()

  @spec publish(String.t(), map()) :: :ok | {:error, term()}
  def publish(subject, payload) do
    case Sift.encode(payload) do
      {:ok, json} ->
        case Platform.Nats.connection_pid(@connection) do
          nil ->
            Metrics.count_drop("Nats/PublishDropped", :not_connected)
            {:error, :not_connected}

          _pid ->
            Platform.Nats.publish(@connection, subject, json)
        end

      {:error, reason} ->
        Metrics.count_drop("Nats/PublishDropped", :encode_error)
        {:error, {:encode, reason}}
    end
  end

  @spec publish_acked(String.t(), map(), [{String.t(), String.t()}] | nil) ::
          :ok | {:error, term()}
  def publish_acked(subject, payload, headers \\ nil) do
    Metrics.measure(:publish_enqueue, fn ->
      enqueue(subject, payload, Trace.headers_for(subject, headers))
    end)
  end

  defp enqueue(subject, payload, headers) do
    case Publisher.enqueue(subject, Sift.encode!(payload), headers) do
      :ok ->
        :ok

      {:error, :overloaded} = error ->
        Metrics.count_drop("Nats/PublishDropped", :overloaded)
        error

      {:error, :not_connected} = error ->
        Metrics.count_drop("Nats/PublishDropped", :not_connected)
        error

      {:error, _reason} = error ->
        Metrics.count_drop("Nats/PublishDropped", :enqueue_error)
        error
    end
  end

  @doc false
  @spec parse_pub_ack(binary()) :: :ok | {:error, term()}
  def parse_pub_ack(body) do
    cond do
      :binary.match(body, ~s("error")) != :nomatch ->
        case Sift.decode(body) do
          {:ok, %{"error" => error}} -> {:error, {:pub_ack, error}}
          _ -> {:error, :bad_pub_ack}
        end

      :binary.match(body, ~s("seq":)) == :nomatch ->
        {:error, :bad_pub_ack}

      :binary.match(body, ~s("duplicate":true)) != :nomatch ->
        Metrics.count("Nats/PublishDeduped")
        :ok

      true ->
        :ok
    end
  end
end
