---
section: Fixed
user: A failed first write of secret.key no longer blocks every later start.
---
On the first start the 32-byte key was written straight into `secret.key` without an fsync. A failed write (disk full) or an interrupted one (power cut) left a 0-byte file, and every later start stopped with "secret.key has 0 bytes, want 32" until an operator deleted it by hand. A power cut shortly after a first device password was saved could also leave the database holding a sealed password and no key to open it. The key is now written to a temp file in the data directory, fsynced, linked to `secret.key` (it is never replaced if another start created it first), and the directory is fsynced, so the file either holds the whole key or does not exist; the temp file is removed when the write fails. A 0-byte `secret.key` left by an earlier version still has to be deleted by hand (#1363, thanks @Beehtrix)
