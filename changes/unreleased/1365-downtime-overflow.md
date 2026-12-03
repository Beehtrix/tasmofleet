---
section: Fixed
user: A huge Wi-Fi downtime in a status message no longer shows a wrong duration.
---
A `Wifi.Downtime` in a device's status message with a very large day count, hour, minute or second field overflowed `time.Duration`, so `parseDowntime` accepted it and the device page and the health event showed a wrapped, possibly negative duration. The value is now refused like any other malformed one and the last good downtime is kept: the day count may not exceed 100000, hours may not exceed 23, and minutes and seconds may not exceed 59 (#1365, thanks @Beehtrix)
