package main

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/picker"
)

// The page's verbs: every command the culprits page registers, with the
// words the palette and help show.

// commandSpecs are the page's commands. Those tagged "user" are listed in
// the palette; the others are plumbing for inputs, modals and effects.
func commandSpecs() []core.CommandSpec {
	user := func(id, desc string) core.CommandSpec {
		return core.CommandSpec{ID: id, Description: desc, Tags: []string{"user"}}
	}
	internal := func(id, desc string) core.CommandSpec { return core.CommandSpec{ID: id, Description: desc} }
	specs := []core.CommandSpec{
		user("filter.open", "Filter the culprits (every column)"),
		user("filter.clear", "Clear the filter"),
		user("filter.mode.cycle", "Cycle the filter match mode: substring, fuzzy, regex"),
		user("sort.cycle", "Sort by the next field: size, name, used, category, advice"),
		user("sort.reverse", "Reverse the sort order"),
		user("group.cycle", "Group by the next field: none, category, advice, rebuild"),
		user("group.collapse", "Collapse or expand the focused group"),
		user("mark.toggle", "Mark or unmark the focused culprit"),
		user("mark.clear", "Unmark every culprit"),
		user("detail.toggle", "Show or hide the detail pane"),
		user("detail.scroll.down", "Scroll the detail pane down"),
		user("detail.scroll.up", "Scroll the detail pane up"),
		user("split.grow", "Widen the list next to the detail pane"),
		user("split.shrink", "Narrow the list next to the detail pane"),
		user("split.reset", "Reset the detail split"),
		user("culprit.refresh", "Size the culprits again (async)"),
		user("culprit.all.toggle", "List absent culprits too, or only present ones"),
		user("culprit.clean", "Clean the marked culprits (else the focused one): shows the dry run, y applies"),
		user("culprit.clean.all", "Clean every present rebuildable culprit: shows the dry run, y applies"),
		user("culprit.trim.preview", "Dry run of the focused culprit's retention rule: list what trim would remove"),
		user("culprit.trim", "Trim the focused culprit by its retention rule: shows the dry run, y applies"),
		user("culprit.relocate", "Relocate the focused culprit (form, then the dry run; y applies)"),
		user("theme.cycle", "Cycle the theme: dark, light, high contrast"),
		user("density.cycle", "Cycle the density: balanced, compact, spacious"),
		user("palette.open", "Open the command palette"),
		user("help.open", "Show the active key bindings"),
		user("app.close", "Quit"),

		internal("culprit.clean.apply", "Clean after the confirm (names or all)"),
		internal("culprit.trim.apply", "Trim after the confirm"),
		internal("culprit.relocate.apply", "Relocate after the confirm"),
		internal("scan.done", "Sizing finished"),
		internal("trim.planned", "A trim dry run finished"),
		internal("apply.done", "A change finished"),
		internal("input.insert", "Type into the filter"),
		internal("input.backspace", "Delete the last filter character"),
		internal("input.accept", "Keep the filter and return to the list"),
		internal("input.cancel", "Clear the filter and return to the list"),
		internal("palette.insert", "Type into the palette query"),
		internal("palette.backspace", "Delete the last query character"),
		internal("palette.close", "Close the palette"),
		internal(picker.CmdConfirm, "Run the highlighted command"),
		internal(picker.CmdModeCycle, "Cycle the match mode"),
		internal("help.close", "Close help"),
		internal("confirm.yes", "Apply: run what the dry run shows"),
		internal("confirm.no", "Cancel: change nothing"),
		internal("preview.close", "Close the dry run"),
		internal(form.CmdInsert, "Type into the field"),
		internal(form.CmdBackspace, "Delete the last character"),
		internal(form.CmdToggle, "Toggle a yes/no field"),
		internal(form.CmdSubmit, "Submit the form"),
		internal(form.CmdCancel, "Discard the form"),
	}
	return append(specs, input.ReadlineSpecs()...)
}
