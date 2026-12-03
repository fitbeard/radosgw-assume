#!/usr/bin/env python3
"""Development helper to obtain an OIDC access token via Resource Owner Password
Credentials grant (for testing `radosgw-assume` with auth_type=token)."""

import argparse
import base64
import getpass
import json
import os
import sys


def decode_jwt_payload(token):
    """Decode JWT payload claims without verifying the signature."""
    parts = token.split(".")
    if len(parts) != 3:
        return None
    payload = parts[1]
    payload += "=" * ((-len(payload)) % 4)
    try:
        decoded_bytes = base64.urlsafe_b64decode(payload)
        return json.loads(decoded_bytes.decode("utf-8"))
    except Exception as exc:
        print(f"Error decoding JWT: {exc}", file=sys.stderr)
        return None


def discover_token_endpoint(requests_mod, provider_url, ssl_verify):
    discovery_url = provider_url.rstrip("/") + "/.well-known/openid-configuration"
    response = requests_mod.get(discovery_url, verify=ssl_verify, timeout=30)
    response.raise_for_status()
    token_endpoint = response.json().get("token_endpoint")
    if not token_endpoint:
        raise ValueError(f"OIDC discovery document at {discovery_url} is missing token_endpoint")
    return token_endpoint


def get_token(provider_url, client_id, client_secret, username, password, scope="openid", ssl_verify=True):
    import requests

    token_endpoint = discover_token_endpoint(requests, provider_url, ssl_verify)
    data = {
        "grant_type": "password",
        "client_id": client_id,
        "username": username,
        "password": password,
        "scope": scope,
    }
    if client_secret:
        data["client_secret"] = client_secret

    response = requests.post(
        token_endpoint,
        data=data,
        headers={"Content-Type": "application/x-www-form-urlencoded"},
        verify=ssl_verify,
        timeout=30,
    )
    if response.status_code != 200:
        try:
            detail = response.json()
        except ValueError:
            detail = response.text
        raise RuntimeError(f"Token request failed ({response.status_code}): {detail}")

    token_data = response.json()
    access_token = token_data.get("access_token")
    if not access_token:
        raise RuntimeError(f"No access_token in response: {token_data}")
    return access_token


def parse_args():
    parser = argparse.ArgumentParser(
        description="Obtain an OIDC access token via Resource Owner Password Credentials grant (testing only).",
    )
    parser.add_argument(
        "--provider-url",
        default=os.environ.get("OIDC_PROVIDER_URL", ""),
        help="OIDC issuer URL (or env OIDC_PROVIDER_URL)",
    )
    parser.add_argument(
        "--client-id",
        default=os.environ.get("OIDC_CLIENT_ID", ""),
        help="OIDC client ID (or env OIDC_CLIENT_ID)",
    )
    parser.add_argument(
        "--client-secret",
        default=os.environ.get("OIDC_CLIENT_SECRET", ""),
        help="Optional confidential client secret (prefer env OIDC_CLIENT_SECRET)",
    )
    parser.add_argument(
        "--username",
        default=os.environ.get("OIDC_USERNAME", ""),
        help="Username (or env OIDC_USERNAME)",
    )
    parser.add_argument(
        "--scope",
        default=os.environ.get("OIDC_SCOPE", "openid"),
        help="OIDC scope (default: openid)",
    )
    parser.add_argument(
        "--insecure",
        action="store_true",
        help="Disable TLS certificate verification (testing only)",
    )
    parser.add_argument(
        "--decode",
        action="store_true",
        help="Print decoded JWT payload claims to stderr",
    )
    return parser.parse_args()


def main():
    args = parse_args()

    if not args.provider_url:
        print("Error: --provider-url or OIDC_PROVIDER_URL is required", file=sys.stderr)
        sys.exit(1)
    if not args.client_id:
        print("Error: --client-id or OIDC_CLIENT_ID is required", file=sys.stderr)
        sys.exit(1)

    username = args.username or input("Username: ").strip()
    if not username:
        print("Error: username cannot be empty", file=sys.stderr)
        sys.exit(1)

    password = os.environ.get("OIDC_PASSWORD") or getpass.getpass("Password: ")
    if not password:
        print("Error: password cannot be empty", file=sys.stderr)
        sys.exit(1)

    try:
        token = get_token(
            provider_url=args.provider_url,
            client_id=args.client_id,
            client_secret=args.client_secret,
            username=username,
            password=password,
            scope=args.scope,
            ssl_verify=not args.insecure,
        )
    except Exception as exc:
        print(f"Error: {exc}", file=sys.stderr)
        sys.exit(1)

    print(token)
    if args.decode:
        payload = decode_jwt_payload(token)
        if payload:
            print(json.dumps(payload, indent=2), file=sys.stderr)


if __name__ == "__main__":
    main()
