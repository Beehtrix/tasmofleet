---
section: Fixed
user: Oversized decoder output is refused again.
---
The 8 MiB limit on decode-config's output was not applied: the buffer that collects it embedded `bytes.Buffer`, so `io.Copy` used the promoted `ReadFrom` and skipped the capping `Write`. More than 8 MiB of valid JSON was accepted. The buffer is a named field now, so only the capped `Write` is reachable; the same for the 4 KiB stderr cap (#1406, thanks @nofuturekid)
