---
section: Fixed
user: After a refused save, the Settings page still shows your unsaved changes.
---
Settings (#1358): the save bar compared a field with what the page loaded with, and after a refused save the page loads with the rejected value, so it read "No unsaved changes" with no dot on the tab and no warning on leaving. The server now draws the stored value next to every field (the broker host, port and TLS too) and the bar compares with it: a refused edit stays unsaved, leaving asks, and Discard shows what is stored.
