---
section: Changed
user: Devices → Device backups opens on the devices that need attention
---
Devices → Device backups opens on the devices that need attention (no backup, older than the limit, or a failed last run) while there are any, and on All otherwise (#1127). The device table is paged at 25, the filter chips that count 0 are no longer drawn (All and the one you are on stay), All has its own address (`?filter=all`), "No backup" is plain text, and the columns read Backups, Files, Last backup and Result. The Storage card is one line of totals with a link to the devices without a backup, the three cleanup cards open with "Show affected devices (N)", "Show backups (N)" and "Show files (N)", and the Last run card names the Schedule card. The small grey explanations on the page are 13 px. At 375 px with 60 devices the page is 3,388 px tall instead of 6,253 px.
