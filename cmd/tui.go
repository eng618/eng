package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/eng618/eng/internal/ui/tui"
)

// groupTitles maps cobra GroupIDs to human-readable group titles.
var groupTitles = map[string]string{
	"devtools": "Developer Tools",
	"envops":   "Environment & Ops",
	"mgmt":     "Management & Workflows",
	"meta":     "Meta",
}

// groupOrder defines the display order of groups.
var groupOrder = []string{"devtools", "envops", "mgmt", "meta"}

// TUICmd is the hidden command that launches the interactive command browser.
// It is wired to run when `eng` is invoked with no subcommand on a TTY.
var TUICmd = &cobra.Command{
	Use:    "tui",
	Short:  "Open the interactive command browser",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		commands := buildCommandTree(GetRootCommand())
		return tui.Run(commands)
	},
}

// buildCommandTree converts the cobra command tree into tui.Command
// descriptors, grouped by GroupID. Hidden commands and the built-in
// help/completion commands are excluded.
func buildCommandTree(root *cobra.Command) []tui.Command {
	groupCmds := make(map[string][]*cobra.Command)
	var orderedGroups []string

	for _, c := range root.Commands() {
		if shouldSkip(c) {
			continue
		}
		gid := c.GroupID
		if gid == "" {
			gid = "other"
		}
		if _, ok := groupCmds[gid]; !ok {
			groupCmds[gid] = nil
			orderedGroups = append(orderedGroups, gid)
		}
		groupCmds[gid] = append(groupCmds[gid], c)
	}

	// Sort groups so known ones come first in groupOrder, then alphabetically.
	sort.Slice(orderedGroups, func(i, j int) bool {
		oi := indexOf(groupOrder, orderedGroups[i])
		oj := indexOf(groupOrder, orderedGroups[j])
		if oi != -1 && oj != -1 {
			return oi < oj
		}
		if oi != -1 {
			return true
		}
		if oj != -1 {
			return false
		}
		return orderedGroups[i] < orderedGroups[j]
	})

	var commands []tui.Command
	for _, gid := range orderedGroups {
		title := groupTitles[gid]
		if title == "" {
			title = strings.ToUpper(gid[:1]) + gid[1:] + " (Other)"
		}
		cmds := groupCmds[gid]
		// Sort commands alphabetically within a group.
		sort.Slice(cmds, func(i, j int) bool {
			return cmds[i].Name() < cmds[j].Name()
		})
		var subs []tui.Command
		for _, c := range cmds {
			sub := buildCommand(c, []string{c.Name()})
			sub.GroupID = gid // leaves inherit their group id
			subs = append(subs, *sub)
		}
		commands = append(commands, tui.Command{
			Path:        []string{gid},
			Name:        gid,
			Short:       fmt.Sprintf("%d commands", len(subs)),
			GroupID:     gid,
			GroupTitle:  title,
			Executable:  false,
			Subcommands: subs,
		})
	}
	return commands
}

func shouldSkip(c *cobra.Command) bool {
	if c.Hidden {
		return true
	}
	name := c.Name()
	return name == "help" || name == "completion"
}

// buildCommand converts a single cobra command (and its subcommands) into a
// tui.Command. path is the command path from the group root downward.
func buildCommand(c *cobra.Command, path []string) *tui.Command {
	cmd := &tui.Command{
		Path:       append([]string{}, path...),
		Name:       c.Name(),
		Short:      c.Short,
		Long:       c.Long,
		Example:    c.Example,
		Executable: c.Runnable(),
		Hidden:     c.Hidden,
		Flags:      buildFlags(c),
	}

	// Recurse into subcommands.
	subs := c.Commands()
	if len(subs) > 0 {
		var children []tui.Command
		for _, sub := range subs {
			if shouldSkip(sub) {
				continue
			}
			childPath := append(append([]string{}, path...), sub.Name())
			children = append(children, *buildCommand(sub, childPath))
		}
		if len(children) > 0 {
			sort.Slice(children, func(i, j int) bool {
				return children[i].Name < children[j].Name
			})
			cmd.Subcommands = children
		}
	}
	return cmd
}

func buildFlags(c *cobra.Command) []tui.Flag {
	var flags []tui.Flag
	seen := make(map[string]bool)
	add := func(f *pflag.Flag) {
		if f == nil || f.Hidden || seen[f.Name] {
			return
		}
		seen[f.Name] = true
		flags = append(flags, tui.Flag{
			Name:      f.Name,
			Shorthand: f.Shorthand,
			Usage:     f.Usage,
			DefValue:  f.DefValue,
		})
	}
	c.LocalFlags().VisitAll(add)
	c.InheritedFlags().VisitAll(add)
	// Stable flag order: alphabetical by name.
	sort.Slice(flags, func(i, j int) bool {
		return flags[i].Name < flags[j].Name
	})
	return flags
}

func indexOf(list []string, item string) int {
	for i, v := range list {
		if v == item {
			return i
		}
	}
	return -1
}
