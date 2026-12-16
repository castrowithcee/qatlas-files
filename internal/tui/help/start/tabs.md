---
title: Tabs
order: 2
keywords: [tabs, close, unsaved, discard, quit, jobs, list]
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
