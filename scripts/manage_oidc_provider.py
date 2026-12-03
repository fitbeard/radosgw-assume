#!/usr/bin/env python3
"""Create or recreate an IAM OIDC identity provider in Ceph RadosGW."""

import os
import sys
from os.path import exists


def print_usage():
    print(
        "Usage: manage_oidc_provider.py <s3-server> <oidc-url> <iam-client-id> "
        "<iam-client-password> <client-ids-file> <thumbprints-file> <ssl-verify>"
    )
    print("\nPass '-' for <iam-client-id> and <iam-client-password> to read "
          "AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY from the environment.")
    print("\nExample:")
    print(
        "  python3 scripts/manage_oidc_provider.py https://storage.example.com "
        "https://token.actions.githubusercontent.com - - "
        "scripts/client_ids_github.txt thumbprints_github.txt true"
    )


def read_entries(file_path, label):
    if not exists(file_path):
        print(f"Error: {label} file '{file_path}' not found", file=sys.stderr)
        sys.exit(1)
    try:
        with open(file_path, "r", encoding="utf-8") as handle:
            entries = [
                line.strip()
                for line in handle
                if line.strip() and not line.strip().startswith("#")
            ]
    except OSError as exc:
        print(f"Error reading {label} file '{file_path}': {exc}", file=sys.stderr)
        sys.exit(1)
    if not entries:
        print(f"Error: {label} file '{file_path}' contains no entries", file=sys.stderr)
        sys.exit(1)
    return entries


def normalize_provider_path(oidc_url):
    trimmed = oidc_url.strip().rstrip("/")
    for prefix in ("https://", "http://"):
        if trimmed.startswith(prefix):
            return trimmed[len(prefix):]
    return trimmed


def main():
    if len(sys.argv) != 8 or sys.argv[1] in ("-h", "--help"):
        print_usage()
        sys.exit(0 if len(sys.argv) > 1 and sys.argv[1] in ("-h", "--help") else 1)

    s3_server = sys.argv[1]
    oidc_url = sys.argv[2].strip().rstrip("/")
    iam_client_id = os.environ.get("AWS_ACCESS_KEY_ID", "") if sys.argv[3] == "-" else sys.argv[3]
    iam_client_password = os.environ.get("AWS_SECRET_ACCESS_KEY", "") if sys.argv[4] == "-" else sys.argv[4]
    client_ids_file = sys.argv[5]
    thumbprints_file = sys.argv[6]
    ssl_verify = sys.argv[7].lower() in ("true", "1", "yes")

    if not iam_client_id or not iam_client_password:
        print("Error: IAM credentials are required (pass arguments or '-' with AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY)", file=sys.stderr)
        sys.exit(1)

    client_ids = read_entries(client_ids_file, "client IDs")
    thumbprints = read_entries(thumbprints_file, "thumbprints")

    print(f"Endpoint:    {s3_server}")
    print(f"OIDC URL:    {oidc_url}")
    print(f"SSL verify:  {ssl_verify}")
    print(f"Client IDs:  {len(client_ids)} ({', '.join(client_ids)})")
    print(f"Thumbprints: {len(thumbprints)}")

    try:
        import boto3

        iam_client = boto3.client(
            "iam",
            aws_access_key_id=iam_client_id,
            aws_secret_access_key=iam_client_password,
            endpoint_url=s3_server,
            region_name="",
            verify=ssl_verify,
        )
    except Exception as exc:
        print(f"Error creating IAM client: {exc}", file=sys.stderr)
        sys.exit(1)

    expected_oidc_arn = f"arn:aws:iam:::oidc-provider/{normalize_provider_path(oidc_url)}"
    existing_provider = None

    try:
        oidc_response = iam_client.list_open_id_connect_providers()
        for provider in oidc_response.get("OpenIDConnectProviderList", []):
            if provider.get("Arn") == expected_oidc_arn:
                existing_provider = provider
                break

        if existing_provider:
            print(f"\nFound existing OIDC provider: {existing_provider['Arn']}")
            detail = iam_client.get_open_id_connect_provider(
                OpenIDConnectProviderArn=existing_provider["Arn"]
            )
            current_client_ids = detail.get("ClientIDList", [])
            current_thumbprints = detail.get("ThumbprintList", [])

            client_ids_match = set(current_client_ids) == set(client_ids)
            thumbprints_match = set(current_thumbprints) == set(thumbprints)
            if client_ids_match and thumbprints_match:
                print("Configuration already matches; no changes needed.")
                sys.exit(0)

            print("Configuration differs from existing provider:")
            if not client_ids_match:
                added = sorted(set(client_ids) - set(current_client_ids))
                removed = sorted(set(current_client_ids) - set(client_ids))
                if added:
                    print(f"  + Client IDs: {', '.join(added)}")
                if removed:
                    print(f"  - Client IDs: {', '.join(removed)}")
            if not thumbprints_match:
                added = sorted(set(thumbprints) - set(current_thumbprints))
                removed = sorted(set(current_thumbprints) - set(thumbprints))
                if added:
                    print(f"  + Thumbprints: {', '.join(added)}")
                if removed:
                    print(f"  - Thumbprints: {', '.join(removed)}")
        else:
            print(f"\nNo existing OIDC provider found for {expected_oidc_arn}")
    except Exception as exc:
        print(f"Error checking existing OIDC providers: {exc}", file=sys.stderr)
        sys.exit(1)

    if existing_provider:
        print("\nRadosGW requires deleting and recreating the OIDC provider to update it.")
        print("This briefly interrupts OIDC authentication until recreation finishes.")
        while True:
            response = input("Recreate the OIDC provider? [y/N]: ").lower().strip()
            if response in ("n", "no", ""):
                print("Operation cancelled.")
                sys.exit(0)
            if response in ("y", "yes"):
                break
            print("Please enter 'y' or 'n'.")

        try:
            iam_client.delete_open_id_connect_provider(
                OpenIDConnectProviderArn=existing_provider["Arn"]
            )
            print(f"Deleted existing provider: {existing_provider['Arn']}")
        except Exception as exc:
            print(f"Error deleting existing OIDC provider: {exc}", file=sys.stderr)
            sys.exit(1)

    try:
        create_response = iam_client.create_open_id_connect_provider(
            Url=oidc_url,
            ClientIDList=client_ids,
            ThumbprintList=thumbprints,
        )
        new_oidc_arn = create_response["OpenIDConnectProviderArn"]
        print(f"Created OIDC provider: {new_oidc_arn}")
    except Exception as exc:
        print(f"Error creating OIDC provider: {exc}", file=sys.stderr)
        sys.exit(1)

    try:
        verified = iam_client.get_open_id_connect_provider(OpenIDConnectProviderArn=new_oidc_arn)
        print(f"Verified provider URL: {verified.get('Url')}")
        print(f"  Client IDs:  {len(verified.get('ClientIDList', []))}")
        print(f"  Thumbprints: {len(verified.get('ThumbprintList', []))}")
    except Exception as exc:
        print(f"Warning: could not verify OIDC provider: {exc}", file=sys.stderr)


if __name__ == "__main__":
    main()
