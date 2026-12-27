---
title: Update
order: 4
keywords: [update, release, version, install, migrate]
screens: [update, update/done, update/failed, update/versions, update/change, update/loses]
---
# Looking for a new version

{update} looks for a newer release of qfiles in the update channel of this device. You go on working meanwhile. When a newer release is out, the header says `Update` with the old and the new version beside the name, and a click on it does the same.

- Where there is none, a short message says that qfiles is up to date, and the header shows only the running version again.
- A development build cannot update itself and says so.
- A release you left for an older version is not offered again. The message says that it is skipped. A newer release is offered.

# The update channel

The setting `update channel` under "Only this device" says which releases {update}, `qfiles update` and the start look for. A file shared between devices does not carry it over.

- **stable:** stable releases only. This is the default, also where a release candidate is installed.
- **release candidates:** release candidates as well, the newest first. They may contain errors and are always named as release candidates.
- Going back to stable never installs an older version. The installed one stays until a newer stable release is out.
- `qfiles update --version` and `change version` work the same in both channels.

# The question

Where a newer release exists, a question names the old and the new version.

- {confirm} installs it. It replaces the program, and this qfiles keeps running the old version until you quit. Other qfiles processes do the same.
- {back} installs nothing.
- Quitting while it installs asks first, since that would stop it.

# After the installation

- A notice says that the new version is installed and runs from the next start on. {back} closes it.
- If it could not take over all data of the old version, the notice says so. `qfiles update migrate` in a shell tries again.
- If the update failed, the notice gives the reason. The installation is unchanged unless it says otherwise. Fix the cause and press {update} again.

# Changing the version

The command `change version`, which {command} finds, has no key of its own. `update version`, `versions`, `rollback` and `downgrade` find it too. It lists the versions of qfiles from new to old: the ten newest stable releases, the release candidates newer than the newest stable one, and the version you run, whatever the update channel. The one you run is marked, and release candidates and older versions are named. It opens at once, and {back} ends the search.

- {confirm} on a version asks before anything is installed. The question names the old and the new version and says whether the new one is older or a release candidate. It says what the new version cannot read of your data. That stays on the disk, and the new version runs without it.
- Where the new version would lose data, qfiles installs nothing and says why. This holds for `qfiles update --version` too.
- Choosing the version you run changes nothing.
- After a yes the installation and its notice are those of an update.
- A release you leave for an older one is not offered by {update}, `qfiles update` or at the start. They offer a newer release of the channel. `change version` still lists it.
- A development build cannot change its version and says so. Without a network the message names the reason.
