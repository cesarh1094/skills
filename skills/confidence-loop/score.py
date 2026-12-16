"""Freeze a confidence-loop baseline or score one adjudicated round. Python 3.9+."""

import argparse
import hashlib
import json
from pathlib import Path

DEFAULTS = {"critical": 25, "major": 10, "minor": 3, "advisory": 0}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def text(value):
    return isinstance(value, str) and bool(value.strip())


def integer(value, low=0, high=100):
    return type(value) is int and low <= value <= high


def unique(pairs):
    obj = {}
    for key, value in pairs:
        require(key not in obj, f"Duplicate JSON key {key!r}")
        obj[key] = value
    return obj


def read(path):
    return json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=unique)


def fields(obj, keys, where, optional=()):
    require(isinstance(obj, dict), f"{where} must be an object")
    missing = set(keys) - obj.keys()
    extra = obj.keys() - set(keys) - set(optional)
    require(not missing, f"{where} needs {sorted(missing)}")
    require(not extra, f"{where} has unknown fields {sorted(extra)}")


def descriptions(mapping, where):
    require(isinstance(mapping, dict) and mapping and
            all(text(k) and text(v) for k, v in mapping.items()),
            f"{where} needs named, nonempty descriptions")


def freeze_id(base):
    fields(base, ["version", "goal", "targets", "reviewers", "limit", "mode"],
           "baseline", ["deductions", "reason", "minimum"])
    require(text(base["version"]) and text(base["goal"]), "Describe version and goal")
    require(base["mode"] in ("review", "fix"), "Choose review or fix mode")
    require(integer(base["limit"], 1, 10**9), "Use a positive round limit")
    require(integer(base.get("minimum", 0)), "Minimum must be 0–100")
    descriptions(base["reviewers"], "reviewers")
    require(isinstance(base["targets"], dict) and base["targets"], "Name each target")
    for name, checks in base["targets"].items():
        require(text(name), "Name each target")
        descriptions(checks, f"{name} criteria")
    points = base.setdefault("deductions", DEFAULTS)
    fields(points, DEFAULTS, "deductions")
    require(all(integer(n) for n in points.values()) and
            points["critical"] >= points["major"] >= points["minor"] > points["advisory"] == 0,
            "Use integer deductions 100 >= critical >= major >= minor > advisory = 0")
    require(points == DEFAULTS or text(base.get("reason")), "Explain custom deductions")
    return hashlib.sha256(json.dumps(base, sort_keys=True).encode()).hexdigest()


def decision(blockers, incomplete):
    if blockers:
        return "blocked"
    return "incomplete" if incomplete else "accepted"


def evaluate(name, data, base):
    fields(data, ["base", "head", "checks", "reviews", "findings"], name)
    require(text(data["base"]) and text(data["head"]), f"Pin both revisions for {name}")
    checks, reviews = data["checks"], data["reviews"]
    fields(checks, [], f"{name} checks", base["targets"][name])
    fields(reviews, [], f"{name} reviews", base["reviewers"])
    require(all(integer(v) for v in reviews.values()), f"{name} reviewer scores must be 0–100")
    missing = sorted(base["reviewers"].keys() - reviews.keys())
    blocked, pending = [], []
    for key in sorted(base["targets"][name]):
        if key not in checks:
            pending.append(key)
            continue
        check = checks[key]
        fields(check, ["status", "evidence"], f"{name}/{key}")
        status = check["status"]
        require(status in ("pass", "fail", "missing", "flaky") and text(check["evidence"]),
                f"{name}/{key} needs pass, fail, missing or flaky and evidence or reason")
        if status == "fail":
            blocked.append(key)
        elif status != "pass":
            pending.append(key)

    findings = data["findings"]
    require(isinstance(findings, list), f"{name} findings must be an array")
    seen, deductions, followups = {}, {}, []
    for item in findings:
        fields(item, ["id", "severity", "scope", "evidence"], f"{name} finding")
        key, level, scope = item["id"], item["severity"], item["scope"]
        require(text(key) and text(item["evidence"]), f"{name}/{key} needs ID and evidence")
        require(key not in base["targets"][name] and key != "minimum score",
                f"{name}/{key} needs a finding ID distinct from check IDs")
        require(text(level) and level in DEFAULTS, f"{name}/{key} has invalid severity")
        require(scope in ("included", "inherited", "outside"), f"{name}/{key} has invalid scope")
        if key in seen:
            require(seen[key] == (level, scope), f"Resolve conflicting verdicts for {name}/{key}")
            continue
        seen[key] = (level, scope)
        if scope != "included" or level == "advisory":
            followups.append(key)
            continue
        deductions[key] = base["deductions"][level]
        if level in ("critical", "major"):
            blocked.append(key)

    score = max(0, 100 - sum(deductions.values()))
    if score < base.get("minimum", 0):
        blocked.append("minimum score")
    provisional = bool(missing or pending)
    return dict(base=data["base"], head=data["head"], score=score, deductions=deductions,
                status=decision(blocked, provisional),
                blockers=sorted(blocked), followups=sorted(followups), pending=pending,
                missingReviewers=missing, provisional=provisional, reviews=reviews)


def score(base, record, digest):
    fields(record, ["baseline", "round", "targets", "failedAttempts"], "round")
    require(record["baseline"] == digest, "Use the frozen baseline ID for this round")
    number = record["round"]
    require(integer(number, 1, base["limit"]), "Round outside frozen limit")
    fields(record["targets"], base["targets"], "round targets")
    results = {k: evaluate(k, v, base) for k, v in record["targets"].items()}
    blockers = {(k, b) for k, v in results.items() for b in v["blockers"]}
    repeated = False
    attempts = record["failedAttempts"]
    require(isinstance(attempts, dict), "Record failedAttempts by target and blocker")
    for name, counts in attempts.items():
        require(name in results and isinstance(counts, dict), f"Invalid attempts for {name}")
        for key, count in counts.items():
            require((name, key) in blockers and integer(count, 1, number - 1),
                    f"Check failed attempts for {name}/{key} against prior rounds")
            repeated |= count >= 2
    incomplete = any(v["provisional"] for v in results.values())
    status = decision(blockers, incomplete)
    if repeated:
        action = "stop after two failed fixes"
    elif incomplete:
        action = "resume missing evidence or reviewers"
    elif status == "accepted" or base["mode"] == "review":
        action = "stop"
    elif number == base["limit"]:
        action = "stop before edits and propose next steps"
    elif all(key == "minimum score" for _, key in blockers):
        action = "propose changes to meet the agreed minimum"
    else:
        action = "address verified blockers and review again"
    return dict(baseline=digest, round=number, status=status, provisional=incomplete,
                action=action, targets=results)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=["freeze", "score"])
    parser.add_argument("file", type=Path, help="baseline.json or a sibling round JSON file")
    args = parser.parse_args()
    folder = args.file.parent
    try:
        base = read(folder / "baseline.json")
        digest = freeze_id(base)
        lock = folder / "baseline.sha256"
        if args.command == "freeze":
            require(args.file.name == "baseline.json", "Freeze baseline.json")
            if not lock.exists():
                with lock.open("x", encoding="utf-8") as out:
                    out.write(digest + "\n")
        require(lock.is_file(), "Freeze baseline.json before scoring")
        require(lock.read_text().strip() == digest, "Baseline changed. Create a new version")
        if args.command == "freeze":
            print(digest)
        else:
            result = score(base, read(args.file), digest)
            print(json.dumps(result, indent=2, sort_keys=True))
    except (ValueError, OSError) as error:
        parser.error(str(error))


if __name__ == "__main__":
    main()
