---
title: Committing
order: 4
keywords: [git, commit, amend, message, hook, signature, refused]
screens: [project/commit, project/amend, project/hooks, project/notcommitted]
---
# Committing

- {project.commit} opens the message in this tab, with the repository and the branch in its title. It starts once something is staged and no conflict is left. {save} commits with the message, `commit now`. {back} leaves the message for later.
- {project.amend} opens the last commit with its message to change it, together with what is staged now. Where the remote has the commit already, a question warns that your branch and the remote will go separate ways: {confirm} goes on, {back} stops.
- Hooks and signatures work as in a shell, and what they say shows. Nobody can answer their questions here.

# After a commit

- If hooks said something, a notice lists it. {back} closes it.
- If Git refused to commit, the message stays and a question names the reason. `open shell` opens a shell in the repository, where Git and its hooks can ask what they need. `back` closes the question and keeps the message.
