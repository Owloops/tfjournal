#!/usr/bin/env python3
"""Generate a fake tfjournal dataset for demos and screenshots.

Usage: demo-data.py <storage-dir> [days]

Writes runs and outputs under <storage-dir> in the layout the local store
expects (runs/YYYY/MM/DD/run_<id>.json, outputs/YYYY/MM/DD/run_<id>.txt).
Every name, commit, branch and address is invented; nothing here comes from a
real environment, so the output is safe to show publicly.
"""

import json
import os
import random
import sys
from datetime import datetime, timedelta

random.seed(7)

USERS = [
    ("Alice Nakamura", "alice.nakamura@example.com"),
    ("Ben Carter", "ben.carter@example.com"),
]
WORKSPACES = {
    "prod/networking/vpc": ["aws_vpc.main", "aws_subnet.private", "aws_route_table.private", "aws_nat_gateway.main", "aws_internet_gateway.main"],
    "prod/app/api": ["aws_lambda_function.api", "aws_api_gateway_rest_api.api", "aws_iam_role.api", "aws_cloudwatch_log_group.api"],
    "staging/app/api": ["aws_lambda_function.api", "aws_iam_role.api", "aws_cloudwatch_log_group.api"],
    "dev/data/warehouse": ["aws_s3_bucket.warehouse", "aws_glue_catalog_database.warehouse", "aws_athena_workgroup.warehouse"],
}
BRANCHES = ["main", "feat/api-scaling", "fix/vpc-endpoints", "chore/provider-bump"]
PROGRAMS = [("terraform", ["terraform", "apply"]), ("tofu", ["tofu", "plan"]), ("terragrunt", ["terragrunt", "apply", "-auto-approve"])]


def hexid(n):
    return "".join(random.choice("0123456789abcdef") for _ in range(n))


def fake_output(program, action, resources, failed):
    lines = [f"{program}: Initializing the backend...", "", "Initializing provider plugins...", f"- Finding latest version of hashicorp/aws...", "Terraform has been successfully initialized!", ""]
    if action == "plan":
        lines += ["Terraform used the selected providers to generate the following execution", "plan. Resource actions are indicated with the following symbols:", "  + create", "  ~ update in-place", "", f"Terraform will perform the following actions:", ""]
        lines += [f"  # {r} will be created" if i % 2 == 0 else f"  # {r} will be updated in-place" for i, r in enumerate(resources)]
        lines += ["", "Plan: %d to add, %d to change, 0 to destroy." % (len(resources) // 2 + 1, len(resources) // 2)]
    else:
        lines += [f"{program}[str]------------------------------------------------------------------------", f"{program}[str]Start time: %s" % datetime.now().strftime("%Y-%m-%d %H:%M:%S")]
        for r in resources:
            lines += [f"{program}[str]{r}: Creating...", f"{program}[str]{r}: Still creating... [10s elapsed]", f"{program}[str]{r}: Creation complete after 12s"]
        if failed:
            lines += ["", f"{program}[str]Error: creating Amazon S3 Bucket: operation error S3: PutBucket, https response error StatusCode: 403", "", f"{program}[str]Error: Process completed with exit code 1"]
        else:
            lines += ["", f"{program}[str]Apply complete! Resources: {len(resources)} added, 0 changed, 0 destroyed."]
    lines += ["", "Outputs:", "", 'api_url = "https://api.example.com"', 'bucket = "acme-warehouse-dev"']
    return "\n".join(lines) + "\n"


def make_run(when, workspace, user, ci=False):
    program, cmd = random.choice(PROGRAMS)
    action = next((a for a in cmd if a in ("plan", "apply", "destroy")), "apply")
    failed = random.random() < 0.25
    duration = random.randint(45_000, 480_000)
    resources = WORKSPACES[workspace]
    picked = random.sample(resources, random.randint(2, len(resources)))
    started = when
    res = []
    offset = 0
    for address in picked:
        d = random.randint(800, 45_000)
        res.append({
            "address": address,
            "action": random.choice(["create", "create", "update"]),
            "start_time": (started + timedelta(milliseconds=offset)).isoformat(),
            "end_time": (started + timedelta(milliseconds=offset + d)).isoformat(),
            "duration_ms": d,
            "status": "failed" if failed and address == picked[-1] else "success",
        })
        offset += d + random.randint(200, 2000)
    rid = f"run_{when.strftime('%Y%m%dT%H%M%S')}_{hexid(8)}"
    branch = random.choice(BRANCHES)
    run = {
        "id": rid,
        "workspace": workspace,
        "timestamp": when.isoformat(),
        "duration_ms": duration,
        "status": "failed" if failed else "success",
        "exit_code": 1 if failed else 0,
        "program": program,
        "command": cmd,
        "user": user[0],
        "user_email": user[1],
        "git": {
            "commit": hexid(7),
            "branch": branch,
            "dirty": random.random() < 0.2,
            "remote": "acme-cloud/infrastructure",
            "message": random.choice([
                "feat(api): add autoscaling on request count",
                "fix(vpc): route private subnets through NAT gateway",
                "chore: bump aws provider to 6.x",
                "refactor(warehouse): split Athena workgroup",
            ]),
        },
        "changes": {
            "add": len(picked) if action == "apply" else len(picked) // 2,
            "change": 0 if action == "apply" else len(picked) - len(picked) // 2,
            "destroy": 0,
        },
        "resources": res if action == "apply" else [],
    }
    if ci:
        run["ci"] = {"provider": "github-actions", "workflow": "infra/apply", "actor": user[0], "run_id": hexid(6), "url": "https://github.com/acme-cloud/infrastructure/actions/runs/1"}
    return rid, run, fake_output(program, action, picked, failed)


def main():
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    base = sys.argv[1]
    days = int(sys.argv[2]) if len(sys.argv) > 2 else 14
    now = datetime.now().astimezone().replace(microsecond=0)
    count = 0
    for day in range(days):
        for _ in range(random.randint(0, 3)):
            when = now - timedelta(days=day, hours=random.randint(0, 10), minutes=random.randint(0, 59))
            workspace = random.choice(list(WORKSPACES))
            rid, run, output = make_run(when, workspace, random.choice(USERS), ci=random.random() < 0.2)
            d = when.strftime("%Y/%m/%d")
            os.makedirs(os.path.join(base, "runs", d), exist_ok=True)
            os.makedirs(os.path.join(base, "outputs", d), exist_ok=True)
            with open(os.path.join(base, "runs", d, rid + ".json"), "w") as f:
                json.dump(run, f, indent=2)
            with open(os.path.join(base, "outputs", d, rid + ".txt"), "w") as f:
                f.write(output)
            count += 1
    print(f"wrote {count} runs to {base}")


if __name__ == "__main__":
    main()
