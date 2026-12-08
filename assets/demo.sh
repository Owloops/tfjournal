#!/usr/bin/env bash
# Record assets/demo.gif with fake data only.
#
# Builds a binary, creates a fake "terraform" that only prints output, a fake
# git repository with a fake identity, and fake runs in an isolated storage
# directory, then records the tape. Nothing under ~/.local/share/tfjournal or
# the current repository is read or written.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bin=/tmp/tfjournal-demo/bin
home=/tmp/tfjournal-demo/home
repo=/tmp/acme-infra/prod/app/api
data=/tmp/tfjournal-demo/data

rm -rf /tmp/tfjournal-demo /tmp/acme-infra
mkdir -p "$bin" "$home" "$repo"

go build -ldflags "-X main.version=v0.0.0-demo" -o "$bin/tfjournal" "$root"
python3 "$root/assets/demo-data.py" "$data" >/dev/null

cat > "$home/.gitconfig" <<'EOF'
[user]
	name = Alice Nakamura
	email = alice.nakamura@example.com
[init]
	defaultBranch = main
EOF

cat > "$bin/terraform" <<'EOF'
#!/usr/bin/env bash
# The recorder asks for the workspace name; answer like a real "default" workspace.
if [ "$1" = "workspace" ]; then echo default; exit 0; fi
echo "Initializing the backend..."
echo "Initializing provider plugins..."
echo "- Finding latest version of hashicorp/aws..."
echo "Terraform has been successfully initialized!"
echo
echo "Terraform will perform the following actions:"
echo
echo "  # aws_iam_role.api will be created"
echo "  # aws_lambda_function.api will be created"
echo "  # aws_api_gateway_rest_api.api will be created"
echo "Plan: 3 to add, 0 to change, 0 to destroy."
echo
echo "aws_iam_role.api: Creating..."
echo "aws_iam_role.api: Creation complete after 2s"
echo "aws_lambda_function.api: Creating..."
sleep 1
echo "aws_lambda_function.api: Still creating... [10s elapsed]"
echo "aws_lambda_function.api: Creation complete after 11s"
echo "aws_api_gateway_rest_api.api: Creating..."
echo "aws_api_gateway_rest_api.api: Creation complete after 3s"
echo
echo "Apply complete! Resources: 3 added, 0 changed, 0 destroyed."
echo
echo "Outputs:"
echo 'api_url = "https://api.example.com"'
EOF
chmod +x "$bin/terraform"

git -C "$repo" init -q
git -C "$repo" -c core.hooksPath=/dev/null commit -q --allow-empty -m "feat(api): add lambda and api gateway"

# vhs cannot set variables whose value contains a path, so the environment is
# passed to vhs itself. GIT_CONFIG_GLOBAL gives every git command the fake identity.
cd "$root"
PATH="$bin:$PATH" \
	TFJOURNAL_STORAGE_PATH="$data" \
	GIT_CONFIG_GLOBAL="$home/.gitconfig" \
	GIT_CONFIG_NOSYSTEM=1 \
	vhs assets/demo.tape
