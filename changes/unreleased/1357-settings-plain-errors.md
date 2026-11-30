---
section: Fixed
user: A setting that is not a number, a duration, a network list or true/false now says what to enter.
---
Settings (#1357): a value that does not parse is refused with a plain sentence next to the field and in the start-up error of an environment variable ("Enter a whole number, such as 5.", "Enter a duration such as 720h (30 days).", "10.0.0.300/24 is not a network. Enter networks such as 192.168.1.0/24, separated by commas.", "Enter true or false."), no longer with the text of the Go parser (`time: invalid duration "abc"`). A days field (audit retention, backup minimum age) says "Enter a whole number of days, such as 30."
