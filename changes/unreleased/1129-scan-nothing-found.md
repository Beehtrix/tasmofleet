---
section: Changed
user: A network scan that finds nothing now says what to try next
---
The network scan's results page no longer ends in a dead end when nothing answered: it names the scanned ranges and offers "Add by address" and "Change range". The summary line leaves out zero counters ("254 addresses scanned, no Tasmota device found."), the ranges field, status and results sit in a card like the Add page's scan box, "Back to Add devices" is a button, a scan you stopped says how many addresses it probed, and a filter without matches no longer claims that nothing answered (#1129)
