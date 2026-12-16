---
title: Update
order: 4
keywords: [update, release, version, install, migrate]
screens: [update, update/done, update/failed]
---
# Looking for a new version

{update} looks for a newer release of qfiles. You go on working meanwhile. The top line says when a newer release is out, and a click on it does the same.

- Where there is none, a short message says that qfiles is up to date.
- A development build cannot update itself and says so.

# The question

Where a newer release exists, a question names the old and the new version.

- {confirm} installs it. It replaces the program, and this qfiles keeps running the old version until you quit. Other qfiles processes do the same.
- {back} installs nothing.
- Quitting while it installs asks first, since that would stop it.

# After the installation

- A notice says that the new version is installed and runs from the next start on. {back} closes it.
- If it could not take over all data of the old version, the notice says so. `qfiles update migrate` in a shell tries again.
- If the update failed, the notice gives the reason. The installation is unchanged unless it says otherwise. Fix the cause and press {update} again.
