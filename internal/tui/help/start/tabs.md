---
title: Tabs
order: 2
keywords: [tabs, pin, start, close, unsaved, discard, quit, jobs, list]
screens: [tabs, leave, quit]
---
# Tabs

The area Files has tabs for folders, files, projects, searches and output. Every tab shows one place on one host. Its first line names the host and the path, and at the right the branch of a Git repository, where a click opens the project. A mark on the tab stands for unsaved changes.

- {tab.new} opens the marked entry, or the current place once more, in a new tab.
- {tab.prev} and {tab.next} switch tabs, {tab.move.left} and {tab.move.right} move the tab.
- {tab.close} closes the tab.

# All tabs

{tab.list} lists all open tabs with their place.

- Type to filter the list by title. {enter} switches to the marked tab.
- {tab.close}, {tab.move.left} and {tab.move.right} act on the marked tab.
- {back} closes the list and stays where you were.

# Discarding changes

A question opens where closing a tab, or leaving the settings, would drop unsaved changes.

- {confirm} discards them and goes on with what you asked for.
- {back} keeps everything as it is. The tab stays open.

# Quitting

{quit} quits at once where nothing is at stake. Otherwise one question names every tab with unsaved changes and every job that still runs.

- {confirm} discards the changes, or stops the jobs, and quits. What a job has completed by then stays, the rest is not done.
- {back} does not quit and leaves everything running.

# Pinned tabs

A pinned tab opens with every start of qfiles, in every window. It stands left of the other tabs and begins with `■` (`#` in a plain terminal). All other tabs last until you quit.

- Search for `pin tab` under {command} to pin the active tab, and once more to unpin it. This works for folders, files you view or edit, projects and their history.
- {tab.move.left} and {tab.move.right} change the order of the pinned tabs for good.
- Closing a pinned tab, or going elsewhere in it, counts for this window only. The next start opens the pinned place again.
- A start shows the current folder, or the place you named, behind the pinned tabs. Where that place is pinned, its tab opens instead.
- A pinned tab reads its place only when you switch to it. Until then qfiles does not connect to its host.
- Other windows take over a change with their next start. The list is in `~/.qatlas/files/tabs.yaml`, which you may edit.
