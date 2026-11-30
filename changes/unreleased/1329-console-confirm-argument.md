---
section: Fixed
user: The console's confirmation shows the command it is about to send, value included, unless the value may be a secret.
---
Console confirmation (#1329, thanks @Noschvie): the card showed the log's text, so `MqttHost mqtt.example.lan` read `MqttHost ***` and a typo could not be seen before sending. It now shows the exact command that is sent, in mono on its own line. The value stays masked (`Name ***`) for a password, key, token or Wi-Fi name, and for any command whose argument names one (a `Rule`, `Json`, `Publish`, `Br`, `Script` or `Backlog` part holding `WebPassword`, for example); a pasted `user:pass@` is masked too. The console log, history and audit log are unchanged.
