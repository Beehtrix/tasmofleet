---
section: Fixed
user: A password or secret typed again for a new broker, sign-in provider, webhook or mail server is used there
---
A stored secret typed again with its old value in the same save that changes its target (#1361) is now stored for the new target: before, the MQTT password typed again next to a new broker address (likewise the client secret with a new sign-in provider address, the webhook secret with a new webhook address, the mail password with a new mail server or user) was dropped without a hint, so the new broker was used without a password, the webhook without its secret and the mail server without a login, and after a restart the page asked for it again. The audit log lists the secret as changed, masked.
