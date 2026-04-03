# Lessons Learned — Google OAuth Login

**Date:** 2026-04-03
**Branch:** `004-bpm-execution-gap`
**Feature:** Google Sign-In for BPMS using Google Identity Services (GSI)

---

## 1. GSI is simpler than traditional OAuth redirect flow

Google Identity Services (the newer `accounts.google.com/gsi/client` library) eliminates the need for server-side authorization code exchange. The GSI button renders via JavaScript and returns an **ID token directly** in a client-side callback. The backend only needs to verify that token — no token exchange, no client secret on the server, no redirect dance.

**Takeaway:** For apps that only need user identity (not Google API access), GSI is dramatically simpler than the classic OAuth 2.0 authorization code flow.

---

## 2. Google tokeninfo endpoint for server-side verification

Using `https://oauth2.googleapis.com/tokeninfo?id_token=...` is the simplest way to verify a Google ID token on the backend. No need to pull in Google client libraries for Go — just a plain HTTP GET that returns the token claims (email, name, sub, aud, etc.).

**Trade-off:** This makes an outbound HTTP call on every Google login. For an auth endpoint this is perfectly acceptable — login is infrequent and the latency is negligible compared to the user interaction.

**Takeaway:** Avoid adding heavy dependencies when a single HTTP call does the job. If performance becomes a concern later, switch to local JWT verification with Google's public keys (JWKS).

---

## 3. OAuth users have no password

Users who sign up exclusively via Google never set a password. The `password_hash` column must be nullable (it already was in our schema). The `GetLoginTokenFromCredentials` resolver correctly returns a **"password login not configured"** error when an OAuth-only user attempts password login.

**Takeaway:** Always test the cross-path: OAuth-only users attempting password login, and password users attempting Google login (should link or reject gracefully). This is an easy edge case to miss.

---

## 4. Reuse the login token exchange flow

Both password login and Google login produce a **login token** as an intermediate step. The frontend then calls `getAccessTokensFromLoginToken` identically in both cases. This keeps the auth pipeline unified — only the initial credential verification differs.

```
Password:  credentials → loginToken → accessToken + refreshToken
Google:    idToken     → loginToken → accessToken + refreshToken
```

**Takeaway:** Designing auth as a two-step flow (verify identity → issue session) makes it trivial to add new identity providers. The second step never changes.

---

## 5. GSI script loading requires careful handling

The Google GSI script (`accounts.google.com/gsi/client`) loads asynchronously. The Google Sign-In button can only be rendered **after** the script has loaded. Using the `script.onload` callback pattern ensures the button initializes at the right time. The button renders into a `ref` div managed by React.

**Pattern used:**
1. Create a `<script>` element, set `src` and `async`
2. In `script.onload`, call `google.accounts.id.initialize(...)` and `google.accounts.id.renderButton(...)`
3. Use a React ref for the target div so it exists in the DOM when rendering triggers

**Takeaway:** Always gate third-party SDK initialization behind the script's `onload` event. Never assume the script is available synchronously.

---

## 6. Redirect URL vs popup mode

The Google Cloud Console requires a configured redirect URI (`https://app.isobpms.com/auth`), but GSI defaults to **popup mode** — the consent screen opens in a popup and the callback fires in the original page's JavaScript context. The `/auth` route exists as a fallback for redirect mode but is not used in normal flow.

**Takeaway:** Configure the redirect URI in Google Console even if using popup mode — it is required for the OAuth consent screen configuration. Having the route exist as a fallback is good defensive practice.
