---
section: Fixed
user: A backup that is missing its files now says so
---
A backup whose files could not be taken (the device did not answer, its HTTP was down, the archive could not be built) no longer looks complete. Its row on the Backups tab shows a warning "Partial" badge and the reason, with a link to the device's MQTT password form or its Edit page on the newest one, and the Devices, Backups table reads "Partial" in the device files column instead of "Needs HTTP". The Last run line and the Backed up tile count partial backups apart ("32 backed up, 3 of them partial · 4 failed"). A device that has no file access at all (no file system, firmware older than 14.6.0) stays "Settings only", as that is normal for it (#1197, thanks @Noschvie)
