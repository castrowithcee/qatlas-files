---
title: Unsaved changes
order: 5
keywords: [unsaved, recovery, restore, compare, discard, vault]
screens: [unsaved, unsaved/compare, unsaved/discard]
---
# If qfiles breaks off

- qfiles keeps your unsaved changes on this device, at the latest two seconds after you type. When it ends without you, such as after a lost SSH session, the next start lists them. The area Unsaved shows the list at any time.
- Nothing goes away by itself.
- The text of a file that only root can read goes encrypted into the vault, also while that is locked. Restoring it opens the vault. Without a vault qfiles does not keep such a text and says so above it.
- Once you save or discard a change, its copy is gone.

# The list

The area Unsaved lists them with file, folder, host and time.

- {unsaved.restore} opens the file in a tab with your text. Nothing is saved yet, and a tab that already has other unsaved changes is not touched.
- {unsaved.compare} opens a notice with the lines that differ, `-` only in the file and `+` only in the unsaved text. Where both are equal it says so. {back} closes it.
- {delete} asks first: {confirm} gives up the text for good and leaves the file as it is, {back} keeps it.
