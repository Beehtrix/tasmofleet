---
section: Fixed
user: A topic check that lost the broker connection no longer reports a short list of replies as complete
---
The check that listens for every reply on a device's topic (the Status 5 identity check before a transfer, which reads one reply as the device alone on its topic) never asked whether the broker connection held for the whole listening window. Replies sent while the connection was gone are lost, and the check returned the replies it had, with no error. It now notes the time of its publish and, when the window ends, fails with a timeout (published, outcome unknown, no list) if the bus is down or has put new subscriptions in place since then, the same way as for a dropped message (#1407). A broker restart causes such a gap; so can anyone with broker access who connects with TasmoFleet's client ID (#1439, thanks @Beehtrix)
