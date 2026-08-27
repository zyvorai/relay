# Remaining gaps

**Repo engineering for self-serve / remote customer config: complete.**  
See [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md).

## Not missing product code

Customer-owned only (they configure via Settings + their IT):

| Item | Owner |
|------|--------|
| OIDC client + groups | Customer IdP admin |
| Trusted TLS certs | Customer PKI / cert-manager |
| FasalJet / farm API keys | Customer |
| SMTP/SMS/FCM accounts | Customer |
| Chaos evidence sign-off on their edge | Customer ops |
| Atlas cluster (optional PVC) | Customer storage team |

## Out of claim

Contractual SLAs · Jet credentials in this repo · HA Postgres as default · AgentOps
