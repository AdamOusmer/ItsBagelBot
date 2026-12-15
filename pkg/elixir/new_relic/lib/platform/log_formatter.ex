# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule Platform.LogFormatter do
  @moduledoc "Structured application logs with an explicit metadata policy."

  def install(namespace) when is_atom(namespace) do
    filter = {&__MODULE__.filter/2, Atom.to_string(namespace) <> "."}

    case :logger.add_handler_filter(:default, __MODULE__, filter) do
      :ok -> :ok
      {:error, {:already_exist, _}} -> :ok
    end
  end

  # Filter the output handler only. NATS subscription recovery consumes the original broker report.
  def filter(%{meta: meta, msg: msg} = event, namespace) do
    source = Map.get(meta, :mfa)
    safe = Map.take(meta, [:time, :pid, :gl, :mfa, :domain, :file, :line])

    metadata =
      for {key, value} <- meta, allowed?(key, value), into: safe do
        {key, value}
      end

    %{event | msg: safe_message(msg, source, namespace), meta: metadata}
  end

  defp safe_message({:string, _} = message, {Platform.Metrics, _, _}, _), do: message

  defp safe_message({:string, _} = message, {module, _, _} = source, namespace)
       when is_atom(module) and is_binary(namespace) do
    if String.starts_with?(Atom.to_string(module), namespace),
      do: message,
      else: diagnostic(source)
  end

  defp safe_message(_, source, _), do: diagnostic(source)

  defp diagnostic({module, function, arity})
       when is_atom(module) and is_atom(function) and is_integer(arity),
       do: {:string, "runtime diagnostic at #{module}.#{function}/#{arity}"}

  defp diagnostic(_), do: {:string, "runtime diagnostic"}

  def reason({:error, reason}), do: reason(reason)
  def reason({tag, _}) when is_atom(tag), do: tag
  def reason(%{__exception__: true, __struct__: type}) when is_atom(type), do: type
  def reason(value) when is_atom(value), do: value
  def reason(_), do: :unknown

  def format(level, message, _timestamp, metadata) do
    attributes =
      for {key, value} <- metadata, allowed?(key, value), into: %{} do
        {Atom.to_string(key), to_string(value)}
      end

    line =
      attributes
      |> Map.merge(%{
        "level" => Atom.to_string(level),
        "message" => IO.chardata_to_string(message)
      })
      |> put_entity(System.get_env("NEW_RELIC_APP_NAME", ""))

    [JSON.encode_to_iodata!(line), ?\n]
  end

  defp allowed?(:reason, value), do: is_atom(value) and not is_nil(value)
  defp allowed?(:shard_id, value), do: is_integer(value)
  defp allowed?(_, _), do: false

  defp put_entity(line, ""), do: line
  defp put_entity(line, name), do: Map.put(line, "entity.name", name)
end
