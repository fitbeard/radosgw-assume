# radosgw-assume

CLI tool for obtaining temporary S3 credentials from **Ceph RadosGW** STS using **OpenID Connect (OIDC)** authentication (`AssumeRoleWithWebIdentity`).

It authenticates against an OIDC provider (Keycloak, GitHub Actions, Kubernetes, etc.), exchanges the token with RadosGW's STS endpoint, and delivers short-lived AWS credentials via shell exports, `exec`, an authenticated subshell, or AWS `credential_process`.

```text
┌────────────────┐    ┌─────────────────────┐    ┌──────────────────┐
│ radosgw-assume │    │   OIDC Provider     │    │   RadosGW STS    │
│                │    │  (Keycloak/GitHub)  │    │   Endpoint       │
└───────┬────────┘    └──────────┬──────────┘    └────────┬─────────┘
        │  1. Initiate Auth      │                        │
        ├───────────────────────▶│                        │
        │  2. Device/Browser     │                        │
        │     Flow (PKCE)        │                        │
        │◀───────────────────────┤                        │
        │  3. OIDC Token         │                        │
        │◀───────────────────────┤                        │
        │  4. AssumeRoleWithWebIdentity                   │
        ├────────────────────────────────────────────────▶│
        │  5. Temporary AWS Credentials                   │
        │◀────────────────────────────────────────────────┤
        │  6. Export / Exec / Shell / credential-process  │
```

## Authentication Flows

- **Device flow (`device`, default)**: RFC 8628 device authorization with PKCE for headless terminals and SSH sessions. Optional terminal QR code via `--qr` or `radosgw_oidc_device_qr = true`.
- **Browser flow (`browser`)**: Interactive authorization code flow with PKCE (RFC 7636) using a local `localhost` callback server (default port `8080`, fallback `18088`, configurable via `radosgw_oidc_callback_port`).
- **Token flow (`token`)**: Uses an externally issued OIDC JWT from `RADOSGW_OIDC_TOKEN`, `RADOSGW_OIDC_TOKEN_FILE`, or profile `radosgw_oidc_token_file` / `web_identity_token_file` for CI/CD and Kubernetes workloads.

## Installation

### Homebrew (macOS/Linux)

```bash
brew install fitbeard/tap/radosgw-assume
```

### Binary Download

Download the latest release from [GitHub Releases](https://github.com/fitbeard/radosgw-assume/releases) and place the binary on your `PATH`.

## Quick Start

### Basic Usage

```bash
radosgw-assume -h
Usage: radosgw-assume [OPTIONS]
       radosgw-assume exec [OPTIONS] -- COMMAND [ARG...]
       radosgw-assume shell [OPTIONS]
       radosgw-assume credential-process (-p PROFILE | --env) [OPTIONS]
       radosgw-assume cache <status|clear>
       radosgw-assume doctor [-p PROFILE | --env] [-c FILE] [-v]
       radosgw-assume status
       radosgw-assume completion <bash|zsh|fish>
       radosgw-assume (interactive profile selection)

Options:
  -h, --help                Show this help message and exit
  -V, --version             Show version information and exit
  -e, --env                 Use environment variables for configuration
  -p, --profile PROFILE     Use a specific profile from AWS config
  -c, --config FILE         Path to AWS config file (default: $AWS_CONFIG_FILE or ~/.aws/config)
  -v, --verbose             Show verbose output with detailed information
  -d, --duration DURATION   Session duration (default: 1h, min: 15m, max: 12h)
                            Formats: '3600' (seconds), '60m' (minutes), '1h' (hours)
  -s, --session NAME        Session name (default: radosgw-assume-TIMESTAMP)
                            Only alphanumeric characters and dashes allowed
  -f, --format FORMAT       Export format: posix|fish|dotenv|json (default: posix)
      --show-credentials    Allow credential exports to be printed to a terminal
      --qr                  Display a QR code during device authentication
      --no-prompt           Keep the original prompt in an authenticated shell
      --no-cache            Bypass the credential cache

Commands:
  exec                      Run a command with temporary credentials
  shell                     Start an interactive shell with temporary credentials
  credential-process        Emit AWS process credential provider JSON
  cache status              Show a non-secret credential cache summary
  cache clear [-p PROFILE]  Remove cached temporary credentials (all or one profile)
  doctor                    Run preflight diagnostics for a profile or --env
  status                    Inspect active shell session credentials and expiration
  completion <shell>        Generate shell completion script (bash, zsh, fish)
  version                   Show version information

Examples:
  eval "$(radosgw-assume)"                               # Select and export a profile
  eval "$(radosgw-assume -p myprofile)"                  # Export a specific profile
  eval "$(radosgw-assume --env)"                         # Export environment configuration
  eval "$(radosgw-assume -d 2h -p myprofile)"            # Export a 2-hour session
  eval "$(radosgw-assume -s my-session -p myprofile)"    # Export with a custom session name
  source <(radosgw-assume)                               # Select and export with source
  source <(radosgw-assume -p myprofile)                  # Export a profile with source
  radosgw-assume -f fish -p myprofile | source           # Export credentials in fish shell
  radosgw-assume -f dotenv -p myprofile > .env           # Write credentials in dotenv format
  radosgw-assume -f json -p myprofile | jq .             # Emit credentials as JSON
  radosgw-assume --show-credentials -p myprofile         # Deliberately display credentials
  radosgw-assume --show-credentials --env                # Display environment-configured credentials
  radosgw-assume exec -- aws s3 ls                       # Select profile, then run once
  radosgw-assume exec -p myprofile -- aws s3 ls          # Use specific profile, then run once
  radosgw-assume shell                                   # Select profile, then start a shell
  radosgw-assume shell -p myprofile                      # Start a shell for a specific profile
  radosgw-assume credential-process -p myprofile         # Emit AWS credential_process JSON
  radosgw-assume credential-process -d 12h -p myprofile  # Request and cache a 12-hour session
  radosgw-assume cache status                            # Inspect cache without exposing credentials
  radosgw-assume cache clear                             # Remove all cached credentials
  radosgw-assume cache clear -p myprofile                # Remove cached credentials for one profile
  radosgw-assume doctor -p myprofile                     # Run preflight diagnostics for a profile
  radosgw-assume doctor --env -v                         # Diagnose environment configuration verbosely
  radosgw-assume status                                  # Check active shell session and remaining TTL
  source <(radosgw-assume completion zsh)                # Enable zsh completion with dynamic profiles
  eval "$(radosgw-assume --verbose)"                     # Export with detailed diagnostics

Security:
  Direct terminal credential exports are skipped unless --show-credentials is set.
  Capture them with eval/source, or avoid exporting with exec/shell.

Environment Variables (when using -e/--env):
  RADOSGW_OIDC_PROVIDER      - OIDC issuer URL (required, except for token auth)
  RADOSGW_OIDC_CLIENT_ID     - OIDC client ID (required, except for token auth)
  AWS_ENDPOINT_URL           - RadosGW endpoint URL (required)
  RADOSGW_ROLE_ARN           - Role ARN to assume (required)
  RADOSGW_ROLE_SESSION_NAME  - Role session name (optional, default: radosgw-assume-TIMESTAMP)
  RADOSGW_SESSION_DURATION   - Session duration: 15m-12h or seconds (optional, default: 1h)
  RADOSGW_OIDC_AUTH_TYPE     - Auth type: device|browser|token (optional, default: device)
  RADOSGW_OIDC_TOKEN_TYPE    - OIDC token exchanged with STS: access_token|id_token (optional, default: access_token)
  RADOSGW_OIDC_TOKEN         - Pre-existing OIDC token (for token auth type)
  RADOSGW_OIDC_TOKEN_FILE    - Path to file containing an OIDC token (for token auth type)
  RADOSGW_OIDC_SCOPE         - OIDC scope (optional, default: openid, ignored for token auth)
  RADOSGW_OIDC_PKCE_METHOD   - PKCE method: S256|plain (optional, default: S256)
  RADOSGW_OIDC_CALLBACK_PORT - Browser callback port: 1-65535 (optional, default: 8080/18088)
  RADOSGW_OIDC_AUTH_TIMEOUT  - Browser auth timeout: 1s-15m or seconds (optional, default: 60s)
  RADOSGW_OIDC_DEVICE_QR     - Display QR code in device flow: true|false|1|0 (optional, default: false)
  RADOSGW_SSL_VERIFY         - SSL verification: true|false|1|0 (optional, default: true)
  AWS_CA_BUNDLE              - Custom PEM CA certificate bundle path (optional)

Configuration:
  Edit ~/.aws/config with RadosGW and OIDC settings
  See documentation and configuration format details at https://github.com/fitbeard/radosgw-assume
```

### Export Credentials Into the Current Shell

Use `eval` or `source` to install POSIX shell exports in the current shell:

```bash
eval "$(radosgw-assume)"
source <(radosgw-assume)
```

Other output formats are available via `-f` / `--format`:

```bash
radosgw-assume -f fish -p myprofile | source   # Fish shell (set -gx)
radosgw-assume -f dotenv -p myprofile > .env   # KEY=VALUE for Docker / Compose / CI
radosgw-assume -f json -p myprofile | jq .     # Structured JSON
```

For safety, a direct terminal invocation such as `radosgw-assume -p myprofile` stops before authentication instead of printing credentials to terminal scrollback. This guard applies across all export formats whenever stdout is a terminal; `eval`, `source`, pipes, and file redirection work normally. To print credentials to a terminal anyway, pass `--show-credentials`.

Omitting `-p` opens an interactive profile selector displaying each profile's auth type, endpoint host, role name, and warm cache TTL, with `/` fuzzy filtering. Specify `-p` directly when interaction is not needed:

```bash
eval "$(radosgw-assume -p myprofile)"
source <(radosgw-assume -p myprofile)
```

The `source <(...)` form uses Zsh process substitution. Bash and Ksh installations may support the same syntax; use the portable `eval` form when they do not.

Export mode intentionally sets `AWS_PROFILE` rather than `AWS_ENDPOINT_URL` so it does not override endpoints for other AWS profiles in the same shell. Because AWS CLI does not inherit `endpoint_url` from `source_profile`, define `endpoint_url` directly on profiles used with `eval`/`source`, or use `exec`/`shell` (which scope `AWS_ENDPOINT_URL` to the child process).

### Run a Command Without `eval`

Use `exec` when credentials are needed for one command only:

```bash
radosgw-assume exec -p myprofile -- aws s3 ls
```

Everything after `--` is executed with temporary AWS credentials and `AWS_ENDPOINT_URL` in its environment. The source OIDC token and token file variable are stripped before executing the child command. The parent shell is unchanged, and the command receives the terminal directly with its original exit status and signal behavior. Omit `-p` to select a profile interactively, or use environment configuration:

```bash
radosgw-assume exec -- aws s3 ls
radosgw-assume exec --env -- aws s3 ls
```

### Start an Authenticated Shell

Use `shell` when several interactive commands need the same temporary credentials:

```bash
radosgw-assume shell -p myprofile
```

The command starts an interactive instance of `$SHELL` (or `/bin/sh` when `$SHELL` is unset) and leaves the parent shell unchanged. Type `exit` or press Ctrl+D to return. Bash, Zsh, POSIX SH, Ksh, and Fish prompts are marked with the active profile; Powerlevel10k receives a native prompt segment. Existing shell configuration and themes are loaded normally and are never modified on disk. Use `--no-prompt` to retain the original prompt.

The inner shell receives the same temporary AWS environment as `exec`, plus `RADOSGW_ASSUME_SHELL=1`, `RADOSGW_ASSUME_PROFILE`, and `RADOSGW_ASSUME_PROMPT_LABEL` so prompts and scripts can identify it. Omit `-p` to select a profile interactively, or use `--env` for environment configuration.

### Use as an AWS Process Credential Provider

The `credential-process` command lets AWS CLI, AWS SDKs, IDEs, and other integrations request RadosGW credentials directly:

```bash
radosgw-assume credential-process -p assume-device
```

It writes the AWS process credential provider JSON document to stdout. When a controlling terminal is available, authentication instructions and progress are written there because AWS tooling can capture process stderr; otherwise they fall back to stderr. The command requires an explicit `-p/--profile` or `--env`; integrations must not depend on an interactive profile selector.

Temporary STS credentials are cached by default in the operating system's user cache directory and shared across profile-based `eval`/`source`, `exec`, `shell`, and `credential-process` invocations (environment-variable `--env` mode skips disk caching for `eval`/`source`, `exec`, and `shell` to avoid writes in ephemeral CI or read-only containers). Cache directories and files use `0700` and `0600` permissions, writes are atomic, and concurrent requests for the same profile are locked so they do not open multiple authentication flows. Cache entries are isolated by effective profile configuration, requested duration, and token identity for token authentication. The renewal window is 10% of the requested duration, bounded to a minimum of one minute and a maximum of 15 minutes. Use `--no-cache` on any mode to bypass both cache reads and writes.

The cache is stored in `~/Library/Caches/radosgw-assume/credentials-v1` on macOS. On Linux it is stored in `$XDG_CACHE_HOME/radosgw-assume/credentials-v1`, or `~/.cache/radosgw-assume/credentials-v1` when `XDG_CACHE_HOME` is unset. The hashed `.json` files contain live temporary credentials and must not be displayed, shared, or committed.

Inspect the cache (without exposing keys or credentials) or clear cached temporary credentials for all profiles or a single profile:

```bash
radosgw-assume cache status
radosgw-assume cache clear
radosgw-assume cache clear -p assume-device
```

Clearing the cache forces the next invocation for that profile to authenticate again. Expired, malformed, and incomplete entries are removed automatically whenever the credential cache is used. Cache inspection is read-only and reports entry counts, the cache directory, and non-secret profile expiration metadata (profile name, remaining TTL, and endpoint URL).

Configure a separate AWS consumer profile. Do not add `credential_process` to the RadosGW authentication profile itself: its `role_arn` and `source_profile` keys have different meanings to AWS tooling.

```ini
# Existing RadosGW authentication profile used by radosgw-assume.
[profile assume-device]
source_profile = base
endpoint_url   = https://storage.example.com
role_arn       = arn:aws:iam:::role/examples/KeycloakExample

# Separate profile used by AWS CLI, SDKs, and IDEs.
[profile assume-device-sdk]
credential_process = /absolute/path/to/radosgw-assume credential-process -d 12h -p assume-device
endpoint_url        = https://storage.example.com
```

The `endpoint_url` setting must be repeated in the AWS consumer profile. AWS does not inherit it from the authentication profile, and the process credential JSON format has no endpoint field. Without this setting, AWS CLI may send the temporary RadosGW credentials to an AWS endpoint and report `InvalidAccessKeyId` even though the credentials were issued successfully.

Use an absolute executable path when possible. AWS configuration does not expand `~` or environment variables in `credential_process`. If the path contains spaces, surround the executable path with double quotes.

Test the integration with:

```bash
AWS_PROFILE=assume-device-sdk aws s3 ls
```

AWS credential environment variables take precedence over profiles. If credentials were previously installed with `eval` or `source`, changing `AWS_PROFILE` alone will not activate `credential_process`; stale `AWS_ACCESS_KEY_ID` and `AWS_CREDENTIAL_EXPIRATION` values can instead cause an expired-credentials error. Test from a clean shell or remove the exported credentials for the command:

```bash
env \
  -u AWS_ACCESS_KEY_ID \
  -u AWS_SECRET_ACCESS_KEY \
  -u AWS_SESSION_TOKEN \
  -u AWS_SECURITY_TOKEN \
  -u AWS_CREDENTIAL_EXPIRATION \
  -u AWS_SESSION_EXPIRATION \
  AWS_PROFILE=assume-device-sdk \
  aws s3 ls
```

AWS CLI and SDKs invoke `credential_process` whenever they need credentials and do not cache the output on disk themselves, so `radosgw-assume` serves repeated one-shot calls from its own credential cache until the renewal window unless `--no-cache` is passed.

Browser authentication is recommended for GUI IDE integrations because it can open the provider automatically without terminal output. Device authentication works when the calling application has a controlling terminal where the verification URL and code can be displayed.

### Preflight Diagnostics

Use `doctor` to validate configuration, TLS/CA bundles, OIDC discovery, browser callback port availability, token sources, and RadosGW endpoint reachability without printing secrets or starting an interactive login:

```bash
radosgw-assume doctor -p myprofile
radosgw-assume doctor --env -v
radosgw-assume doctor -c /path/to/config -p myprofile
```

`doctor` exits with `0` when all checks pass (or only produce warnings such as `radosgw_ssl_verify=false`) and `1` when any check fails.

### Inspect Active Session Status

Use `status` to inspect the currently exported shell environment offline without printing any secret keys or tokens:

```bash
radosgw-assume status
```

It reports the active profile (`RADOSGW_ASSUME_PROFILE` / `AWS_PROFILE`), whether you are inside `radosgw-assume shell`, `AWS_ENDPOINT_URL`, credential presence, and remaining TTL from `AWS_CREDENTIAL_EXPIRATION` / `AWS_SESSION_EXPIRATION`. It exits `0` when temporary credentials are present and valid, and `1` when credentials are missing, incomplete, or expired, which makes it usable in shell scripts and prompt hooks.

### Shell Completions

Homebrew installations (`brew install fitbeard/tap/radosgw-assume`) install Bash, Zsh, and Fish completions automatically into Homebrew's standard completion directories on both macOS and Linux:

- **Fish** (installed via Homebrew): works automatically with no extra configuration.
- **Zsh on Apple Silicon macOS**: make sure Homebrew's `site-functions` directory is on `FPATH` in `~/.zshrc` **before** `compinit` (or before `source $ZSH/oh-my-zsh.sh`), then rebuild `~/.zcompdump*` if needed:
  ```zsh
  if type brew &>/dev/null; then
    FPATH="$(brew --prefix)/share/zsh/site-functions:${FPATH}"
  fi
  ```
- **Bash on macOS**: source Homebrew's `bash-completion` profile hook (or the completion file directly) in `~/.bash_profile` / `~/.bashrc`:
  ```bash
  [[ -r "$(brew --prefix)/etc/profile.d/bash_completion.sh" ]] && . "$(brew --prefix)/etc/profile.d/bash_completion.sh"
  # Or without bash-completion:
  # source "$(brew --prefix)/etc/bash_completion.d/radosgw-assume"
  ```

For manual installs or custom shell setups, generate tab-completion scripts with dynamic `-p`/`--profile` completion (respecting `-c`/`--config` and `AWS_CONFIG_FILE`):

#### Bash

```bash
# Load dynamically (add to ~/.bashrc)
source <(radosgw-assume completion bash)

# Or install persistently (Linux, with bash-completion)
mkdir -p ~/.local/share/bash-completion/completions
radosgw-assume completion bash > ~/.local/share/bash-completion/completions/radosgw-assume

# Or on macOS (Homebrew bash-completion@2)
radosgw-assume completion bash > "$(brew --prefix)/etc/bash_completion.d/radosgw-assume"
```

#### Zsh

```zsh
# Load dynamically (add to ~/.zshrc after compinit / oh-my-zsh.sh)
source <(radosgw-assume completion zsh)

# Or install into a dedicated user completions directory (recommended):
mkdir -p ~/.zsh/completions
radosgw-assume completion zsh > ~/.zsh/completions/_radosgw-assume
# Then add to ~/.zshrc BEFORE compinit (or before sourcing oh-my-zsh.sh):
#   fpath=(~/.zsh/completions $fpath)
#   autoload -Uz compinit && compinit

# Oh My Zsh alternative (uses the custom completions directory):
mkdir -p "${ZSH_CUSTOM:-$HOME/.oh-my-zsh/custom}/completions"
radosgw-assume completion zsh > "${ZSH_CUSTOM:-$HOME/.oh-my-zsh/custom}/completions/_radosgw-assume"

# macOS Homebrew alternative:
radosgw-assume completion zsh > "$(brew --prefix)/share/zsh/site-functions/_radosgw-assume"
```

> Avoid writing directly to `${fpath[1]}`. On setups like Oh My Zsh, the first entry in `$fpath` is often a plugin directory (for example `~/.oh-my-zsh/plugins/git`) rather than a user completions directory.

#### Fish

```fish
# Load for current session
radosgw-assume completion fish | source

# Or install persistently
mkdir -p ~/.config/fish/completions
radosgw-assume completion fish > ~/.config/fish/completions/radosgw-assume.fish
```

## Configuration

### AWS Config File

Add RadosGW profiles to `~/.aws/config` (or pass `-c FILE` / set `AWS_CONFIG_FILE`):

```ini
[profile base]
radosgw_oidc_provider    = https://keycloak.example.com/realms/myrealm
radosgw_oidc_client_id   = rgw-client-public
radosgw_oidc_auth_type   = device
radosgw_oidc_scope       = openid
radosgw_oidc_pkce_method = S256
# ca_bundle              = /path/to/ca-bundle.pem  # Optional: custom PEM CA bundle
# radosgw_ssl_verify     = false                   # Testing only; defaults to true

[profile assume-device]
source_profile         = base
endpoint_url           = https://storage.example.com
role_arn               = arn:aws:iam:::role/examples/KeycloakExample
role_session_name      = device-session
radosgw_oidc_device_qr = false  # Optional: set true (or pass --qr) to also display a scannable QR code

[profile assume-browser]
source_profile             = base
endpoint_url               = https://storage.example.com
radosgw_oidc_client_id     = rgw-client-public-browser
role_arn                   = arn:aws:iam:::role/examples/KeycloakExample
radosgw_oidc_auth_type     = browser
radosgw_oidc_scope         = openid
radosgw_oidc_callback_port = 8080  # Optional: 1-65535 (default: 8080 with 18088 fallback)
radosgw_oidc_auth_timeout  = 2m    # Optional: browser login wait timeout, 1s-15m (default: 60s)

[profile full]
endpoint_url             = https://storage.example.com
radosgw_oidc_provider    = https://keycloak.example.com/realms/myrealm
radosgw_oidc_client_id   = rgw-client-public
radosgw_oidc_auth_type   = device
radosgw_oidc_token_type  = access_token  # Optional: access_token (default) or id_token
radosgw_oidc_pkce_method = S256
role_arn                 = arn:aws:iam:::role/examples/KeycloakExample
role_session_name        = my-custom-session
duration_seconds         = 7200          # Optional: 15m-12h (or alias radosgw_session_duration = 2h; overridden by -d/--duration)

[profile workload-token]
endpoint_url            = https://storage.example.com
radosgw_oidc_auth_type  = token
web_identity_token_file = /var/run/secrets/kubernetes.io/serviceaccount/token
role_arn                = arn:aws:iam:::role/examples/KubernetesExample
```

`radosgw_oidc_provider` is the provider's issuer URL, not an authorization or token endpoint. For browser and device authentication, `radosgw-assume` loads `${issuer}/.well-known/openid-configuration`, verifies that the returned issuer matches, and uses the advertised endpoints. Browser authentication requires `authorization_endpoint` and `token_endpoint`; device authentication additionally requires `device_authorization_endpoint`. Token-based authentication does not perform discovery and reads the token from `RADOSGW_OIDC_TOKEN`, `RADOSGW_OIDC_TOKEN_FILE`, or a profile `radosgw_oidc_token_file` / `web_identity_token_file` path (re-read on each invocation so rotated tokens such as Kubernetes projected service account tokens automatically invalidate cached credentials).

### Environment Variables

For configuration-free operation with `-e` / `--env`:

```bash
export AWS_ENDPOINT_URL="https://storage.example.com"
export RADOSGW_OIDC_PROVIDER="https://keycloak.example.com/realms/myrealm"
export RADOSGW_OIDC_CLIENT_ID="rgw-client-public"
export RADOSGW_ROLE_ARN="arn:aws:iam:::role/examples/KeycloakExample"
export RADOSGW_ROLE_SESSION_NAME="my-session" # Optional
export RADOSGW_SESSION_DURATION="2h"          # Optional: 15m-12h or seconds (overridden by -d/--duration)
export RADOSGW_OIDC_AUTH_TYPE="device"        # device|browser|token
export RADOSGW_OIDC_TOKEN_TYPE="access_token" # Optional: access_token (default) or id_token
export RADOSGW_OIDC_TOKEN_FILE="/path/to/jwt" # Optional: token file for auth_type=token (instead of RADOSGW_OIDC_TOKEN)
export RADOSGW_OIDC_SCOPE="openid"            # Optional
export RADOSGW_OIDC_PKCE_METHOD="S256"        # Optional: S256 (default) or plain
export RADOSGW_OIDC_CALLBACK_PORT="8400"      # Optional: browser callback port (1-65535, default: 8080/18088)
export RADOSGW_OIDC_AUTH_TIMEOUT="2m"         # Optional: browser auth timeout (1s-15m, default: 60s)
export RADOSGW_OIDC_DEVICE_QR="false"         # Optional: display QR code in device flow (true|false|1|0)
export RADOSGW_SSL_VERIFY="true"              # Optional
export AWS_CA_BUNDLE="/path/to/ca-bundle.pem" # Optional: custom PEM CA bundle
```

## RadosGW and OIDC Provider Setup

- **[RadosGW STS Configuration](docs/radosgw-setup.md)** - How to configure RadosGW for OIDC authentication
- **[Keycloak](docs/keycloak-setup.md)** - Keycloak configuration
- **[GitHub Actions](docs/github-actions.md)** - Using GitHub's OIDC provider
- **[Kubernetes](docs/kubernetes-setup.md)** - Kubernetes configuration

## Examples

### Development Workflow

```bash
# Set up your profile once
cat >> ~/.aws/config << 'EOF'
[profile myproject]
endpoint_url = https://storage.company.com
radosgw_oidc_provider = https://sso.company.com/realms/engineering
radosgw_oidc_client_id = storage-access
role_arn = arn:aws:iam:::role/DeveloperAccess
EOF

source <(radosgw-assume)

# Run AWS CLI commands with the assumed role
aws s3 ls
```

### CI/CD Pipeline

```yaml
# .github/workflows/deploy.yml
- name: Upload to S3
  env:
    GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
    RADOSGW_ASSUME_RELEASE: "v2.0.5"
    AWS_ENDPOINT_URL: https://storage.example.com
    RADOSGW_ROLE_ARN: "arn:aws:iam:::role/examples/GitHubExample"
    RADOSGW_OIDC_AUTH_TYPE: token
  run: |
    export RADOSGW_OIDC_TOKEN=$(curl -sSL -H "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" "$ACTIONS_ID_TOKEN_REQUEST_URL" | jq -r .value)

    gh release download "${RADOSGW_ASSUME_RELEASE}" \
      --repo fitbeard/radosgw-assume \
      --pattern "*linux-amd64*"

    tar -zxf "radosgw-assume-${RADOSGW_ASSUME_RELEASE}-linux-amd64.tar.gz"

    ./radosgw-assume exec -e -- aws s3 sync ./artifacts s3://deployment-bucket/
```

## Performance Benchmarks

The CLI parser, profile discovery and inheritance, credential-cache key generation and cache-hit path, and session-name validation have network-free benchmarks. Run all of them with allocation reporting:

```bash
go test -run '^$' -bench . -benchmem ./...
```

Benchmark results depend on the host, so compare changes on the same machine and Go version.
