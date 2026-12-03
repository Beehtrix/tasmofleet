---
section: Fixed
---
A page request the browser abandoned (navigation, a closed tab) no longer logs a `WARN` such as `stability: reading restarts` with `context canceled`; real timeouts and other errors still do (#1498, thanks @Beehtrix)
