# Demo seeding scripts

Operator-only scripts outside the deployed Worker used to seed and configure a dedicated demo Site via ReAI's management API (`REAI_USER_API_TOKEN` in environment).

- Every script runs in **dry-run plan mode** by default; writes require `--apply` plus explicit `--tenant-id` / `--site-id`.
- Scripts refuse SKU, publication, or configuration conflicts rather than overwriting unrelated Sites or products.
- Media uploads use content fingerprints for idempotent retries; keep generated local IDs and one-time credentials inside ignored `.local/` and never print raw secrets.
- Seeding scripts never change Adyen configuration, Worker secrets, or DNS.
