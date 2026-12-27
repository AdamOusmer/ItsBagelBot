---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
heading: "Data We Collect"
plain: "Your Twitch handle, chat processed in the moment, aggregated usage stats, optional credentials, and contact email."
---

We collect only what's necessary to provide the service:

- Twitch account information (username, channel ID) provided during OAuth connection
- Chat messages processed in real-time for moderation (not stored permanently). During testing of experimental or beta features, we may temporarily collect and retain a limited sample of Twitch chat messages solely to verify feature readiness and ensure the feature functions properly. Once a feature exits beta, this temporary collection ceases immediately and no further chat messages are retained
- Usage analytics (aggregated, anonymized, no PII). This includes the broad kind of site that sent you to sign in, such as a search engine or an AI assistant, passed in the sign-in link and counted only as a daily total. It uses no cookies or browser storage and is never stored with your account
- Stream totals for your dashboard: when the bot saw each of your streams start and end, and how many chat messages, command answers, redemptions of your Bagel rewards and channel points spent on them it counted. They contain no viewer names and no message text, and are kept until you delete your account
- A short activity log for your dashboard listing what the bot recently did in your channel, such as a command it answered or a Bagel reward someone redeemed, which can include a viewer's display name. Each entry is deleted within 48 hours
- An optional contact email address, if you choose to provide one, used for purchase receipts, gift notifications, and account-related messages. It is encrypted at rest and never used for marketing without your consent
- Optional third-party integration credentials, including API keys, client IDs, client secrets, or custom API authentication tokens (such as for Govee Lights, Spotify song requests, or custom `urlfetch` data sources). These are encrypted at rest, used strictly to execute commands or query endpoints on your behalf, never displayed back to you in plain text, and deleted when you disconnect the integration or remove the key
- Text that a broadcaster's Premium voice alerts read aloud, such as a viewer's display name and the message attached to a cheer, subscription, channel point redemption or `!tts` command. It is processed in real time to create speech and deleted within 10 minutes
- What viewers do in our Twitch extension, Bagel's Pets. When a viewer plays, Twitch sends us the channel and a viewer ID that does not reveal who they are. We keep it for less than two minutes, to set the wait between two turns. When a viewer uses Bits for a snack, Twitch's receipt also contains their Twitch user ID, which we use to show their display name next to the snack on stream. The snack and the name are deleted within 5 minutes
- Technical request and security data processed by Cloudflare, such as IP address, routing data, browser or device information, requested URL, and security events
- Your anonymized analytics choice and, if you opt in, session replays of dashboard pages and reports of dashboard errors, recorded with New Relic as described in Cloudflare, Cookies & Analytics. API keys, secrets, passwords, private overlay links, your channel name and your avatar are masked, and replays are deleted after 8 days
