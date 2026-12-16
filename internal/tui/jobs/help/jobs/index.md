---
title: Jobs
order: 4
keywords: [copy, move, progress, background, stop, retry, failed]
screens: [jobs, jobs/output]
---
# Work in the background

- Copying and moving run as jobs, while every tab stays usable. The header counts them, and a click there leads to the area Jobs.
- Two jobs at once work on the same host. Further ones wait for their turn.
- {jobs.stop} stops the marked job. Files that are complete stay, and half files go.
- A fetch, pull or push shows below the list what Git says, and {enter} shows all of it in a notice called Output.
- When you quit, qfiles asks before it stops a job.

# When something fails

- A job leaves out what it cannot copy and goes on with the rest. The list names each entry with its reason, and {enter} shows all of them in a notice called Left out. {back} closes either notice.
- {jobs.retry} does what is left. That also works after a lost connection or a full disk.
- A move between hosts or disks deletes the source only after everything is at the destination and was read back there. Until then the source stays complete.
- {jobs.clear} takes the jobs that have ended off the list.
