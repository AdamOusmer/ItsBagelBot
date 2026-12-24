// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var cmdModule = ModuleDef{
	ID:               ModCmd,
	Label:            "Command Editor",
	Tagline:          "Manage custom commands from chat, and choose who can.",
	Description:      "Anyone can type !cmd for a link to your public command list. Your team can also manage custom commands from chat: !cmd add, !cmd edit and !cmd remove change the list, !cmd disable turns a command off and keeps its reply (handy for a speedrun or a focused stream), !cmd enable turns it back on, and !cmd perm sets who can use a command. Open a command below to rehearse it and pick who may run it. All of them start at moderators, and Everyone is never an option. Switch the module off to stop !cmd entirely.",
	Category:         "Moderation",
	DefaultEnabled:   true,
	DelegateSections: []string{"modules", "commands"},
	Replies:          []Reply{},
	Commands: []CommandInfo{
		{
			Trigger: "!cmd",
			Aliases: []string{"!cmds", "!command", "!commands"},
			Summary: "Link to your public command list.",
			Preview: "@{user} browse {channel}'s commands here: {url}",
		},
		{
			Trigger:     "!cmd add <name> <response>",
			Summary:     "Create a custom command.",
			Perm:        PermMod,
			PermKey:     "addPerm",
			PreviewArgs: "add hype Let's go!",
			Preview:     "@{user} the command {command} has been added",
		},
		{
			Trigger:     "!cmd edit <name> <response>",
			Summary:     "Change a command reply; its other settings stay.",
			Perm:        PermMod,
			PermKey:     "editPerm",
			PreviewArgs: "edit hype Here we go!",
			Preview:     "@{user} the command {command} has been modified",
		},
		{
			Trigger:     "!cmd remove <name>",
			Summary:     "Delete a custom command (also !cmd delete).",
			Perm:        PermMod,
			PermKey:     "removePerm",
			PreviewArgs: "remove hype",
			Preview:     "@{user} the command {command} has been removed",
		},
		{
			Trigger:     "!cmd disable <name>",
			Summary:     "Turn a command off without deleting it.",
			Perm:        PermMod,
			PermKey:     "disablePerm",
			PreviewArgs: "disable hype",
			Preview:     "@{user} the command {command} is now disabled",
		},
		{
			Trigger:     "!cmd enable <name>",
			Summary:     "Turn a disabled command back on.",
			Perm:        PermMod,
			PermKey:     "enablePerm",
			PreviewArgs: "enable hype",
			Preview:     "@{user} the command {command} is now enabled",
		},
		{
			Trigger:     "!cmd perm <name> <level>",
			Summary:     "Set who can use a command: everyone, sub, vip, mod, lead_mod or broadcaster.",
			Perm:        PermMod,
			PermKey:     "permPerm",
			PreviewArgs: "perm hype vip",
			Preview:     "@{user} who can use {command} is now set to {role}",
		},
	},
}
