package actions

import "slices"

// OpenThread is the operator's opening of a thread on item, an item's ID or
// a document of the project, with title and text, such as the thread that
// tells a story's agent why it was sent back when flai could not open it:
// thread.new, followed by its answer.
func OpenThread(item, title, text string) Action {
	return Action{
		Method: "thread.new",
		Params: map[string]any{"on": item, "title": title, "text": text},
		Label:  "Open the thread on " + item,
		Follow: Follow{Kind: FollowAnswer},
	}
}

// StartTemplateUpgradeAt is the operator's opening of a template upgrade
// session at the template ref, with the template variables vars, name=value
// each: upgrade.start, followed on the Template upgrade page. An empty ref is
// the version flai upgrade would apply, and no vars are the ones the project
// holds, as StartTemplateUpgrade starts it; each is left out of the params
// when empty.
func StartTemplateUpgradeAt(ref string, vars []string) Action {
	a := StartTemplateUpgrade()
	if ref != "" {
		a.Params["ref"] = ref
		a.Label = "Start the template upgrade at " + ref
	}
	if len(vars) > 0 {
		a.Params["vars"] = slices.Clone(vars)
	}
	return a
}

// commandRefusalExamples are one of each action refusal_command.go makes,
// for RefusalExamples.
func commandRefusalExamples() []Action {
	return []Action{
		OpenThread("S-0001", "Sent back by hand", "alex sent S-0001 back from review to in-progress by hand: tests missing"),
		StartTemplateUpgradeAt("1.0.60", []string{"team=billing"}),
	}
}
