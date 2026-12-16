---
title: System folders
order: 3
keywords: [system, warning, etc, operating system, guard]
screens: [system]
---
# The warning

qfiles warns before it changes something in a folder that belongs to the operating system, such as `/etc`. That covers files you save, create, delete, move or give other permissions, also where a link leads there.

The question names the folder, the host and the path it is about, and says that a mistake there can keep the host from starting or working.

- {confirm} goes on with this change. The next change in the folder asks again.
- {system.always} goes on and does not warn again for this system folder until qfiles ends.
- {back} stops the change and leaves everything as it is.
