# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat.Fact do
  alias Platform.ChatContract

  @version ChatContract.version()
  @chat ChatContract.kind(:chat)
  @message_deleted ChatContract.kind(:message_deleted)
  @user_cleared ChatContract.kind(:user_cleared)
  @chat_cleared ChatContract.kind(:chat_cleared)
  @twitch_id ~r/\A[0-9]{1,20}\z/
  @color ~r/\A(#[0-9A-Fa-f]{6})?\z/
  @line_breaks ["\n", "\r"]

  def decode(body, channel, lane) do
    with :nomatch <- :binary.match(body, @line_breaks),
         {:ok, %{} = fact} <- Jason.decode(body),
         true <- envelope?(fact, channel),
         true <- shape?(lane, fact) do
      {:ok, fact}
    else
      _invalid -> :error
    end
  end

  defp envelope?(
         %{"v" => @version, "channel" => channel, "event_id" => event_id, "at" => at},
         channel
       ),
       do: text?(event_id) and timestamp?(at)

  defp envelope?(_fact, _channel), do: false

  defp shape?(:moderation, %{"kind" => @message_deleted, "id" => id}), do: text?(id)
  defp shape?(:moderation, %{"kind" => @user_cleared, "user" => user}), do: target?(user)
  defp shape?(:moderation, %{"kind" => @chat_cleared}), do: true
  defp shape?(:moderation, _fact), do: false
  defp shape?(_tier, %{"kind" => @chat} = fact), do: chat?(fact)
  defp shape?(_tier, _fact), do: false

  defp chat?(%{"id" => id, "user" => user, "badges" => badges, "message" => message}) do
    with true <- text?(id),
         true <- user?(user),
         true <- badges?(badges) do
      message?(message)
    end
  end

  defp chat?(_fact), do: false

  defp target?(%{"id" => id}), do: twitch_id?(id)
  defp target?(_user), do: false

  defp user?(%{"id" => id, "name" => name, "login" => login} = user) do
    with true <- twitch_id?(id),
         true <- text?(name),
         true <- text?(login) do
      color?(user["color"])
    end
  end

  defp user?(_user), do: false

  defp badges?(badges) when is_list(badges), do: Enum.all?(badges, &text?/1)
  defp badges?(_badges), do: false

  defp message?(%{"text" => text, "parts" => parts}) when is_binary(text) and is_list(parts),
    do: Enum.all?(parts, &part?/1)

  defp message?(_message), do: false

  defp part?(%{"t" => "text", "text" => text}), do: is_binary(text)
  defp part?(%{"t" => "emote", "id" => id, "text" => text}), do: text?(id) and is_binary(text)
  defp part?(_part), do: false

  defp color?(nil), do: true
  defp color?(color) when is_binary(color), do: Regex.match?(@color, color)
  defp color?(_color), do: false

  defp twitch_id?(id) when is_binary(id), do: Regex.match?(@twitch_id, id)
  defp twitch_id?(_id), do: false

  defp timestamp?(at) when is_binary(at),
    do: match?({:ok, _at, _offset}, DateTime.from_iso8601(at))

  defp timestamp?(_at), do: false

  defp text?(value), do: is_binary(value) and value != ""
end
