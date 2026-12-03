---
section: Security
---
A write over HTTP to a device stored by hostname now goes to the host that passed the MAC check: the name is resolved once for the check and the write, so a DNS answer that changes between the two can no longer send the write and the stored web login to another host (#1461, thanks @Beehtrix)
