---
section: Fixed
user: The drift view shows a changed timer time and a changed Sleep setting.
---
The drift view now lists a timer whose time was changed on the device (for example Timer1 from 06:00 to 07:00) and a changed configured Sleep; both were dropped before because the filter for clocks and live readings matched them by their name alone. The live clock and the Status 11 readings, SleepMode among them, stay hidden (#1414, thanks @Beehtrix)
