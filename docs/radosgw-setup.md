# RadosGW OIDC Configuration

This guide covers configuring Ceph RadosGW STS for OpenID Connect (OIDC) authentication with `radosgw-assume`.

## Prerequisites

- Ceph RadosGW cluster (Reef 18.2.0+ recommended)
- OIDC Provider (Keycloak, GitHub Actions, Kubernetes, etc.)
- Administrative access to RadosGW configuration
- TLS certificates for RadosGW and the OIDC provider

## RadosGW Configuration

### 1. STS Settings

Add the following to your RadosGW configuration:

```ini
rgw_sts_key = {sts-key}
rgw_s3_auth_use_sts = true
```

### 2. STS Key Generation

Generate a 32-character hexadecimal key (16 random bytes) used by RadosGW to encrypt and decrypt STS session tokens with AES-256-CBC:

```bash
# Outputs 32 hexadecimal characters (16 random bytes)
openssl rand -hex 16

# Example output:
# 2c058cfda4af45f1b5340fece2864a1a
```

Legacy 16-character keys (AES-128-CBC) are still accepted by RadosGW, but should be replaced with a 32-character key.
