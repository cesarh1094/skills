# Scoring contract

Use Python 3.9+ with the standard library. Run commands from the local loop directory. Set `SKILL` to the absolute path containing this skill. Keep one directory per baseline version and one input and result per attempt.

## Freeze

Create `v1/baseline.json`. Replace the example values. For each target, map stable criterion IDs to the exact behavior and required proof. Include the relevant safety constraints, versions, fixed checks and reviewer assignments in the frozen text. Put lengthy definitions in a separate immutable file and include its content hash here. Require every listed reviewer on every target.

```json
{
  "version": "v1",
  "mode": "fix",
  "limit": 3,
  "goal": "Preserve exported totals. Layout changes are outside scope.",
  "reviewers": {
    "a": "Model A, high effort, one reviewer, totals and failure cases",
    "b": "Model B, high effort, one reviewer, totals and coverage"
  },
  "targets": {
    "export": {
      "C1": "Export the synthetic two-row sample. Total must equal 75.",
      "C2": "The unit suite must catch omission of the second row."
    }
  },
  "deductions": { "critical": 25, "major": 10, "minor": 3, "advisory": 0 }
}
```

All target templates start with these deductions. Change them only before round one and include a nonempty `reason` in the baseline. Add `minimum` (integer 0–100) only when agreed. Choose `review` for review-only work. Run the following command and copy its output into the round input.

```sh
python3 "$SKILL/score.py" freeze v1/baseline.json
```

The ID covers the normalized baseline including default deductions. The script saves it to `baseline.sha256` and rejects drift. Preserve both files. For a revised criterion, changed scoring rule or authorized extension, explain the change and freeze a new version. Carry forward round numbers, open defects and attempts in a continuing review. Record the script version or hash with the run. Compare outcomes under one baseline at a time.

## Adjudicate

Apply severity to the **demonstrated impact**. Resolve disagreements with the frozen criteria and write down why. Use one stable ID per underlying cause, even across reviewers, endpoints and rounds. Account for the full impact once per affected target.

| Severity | Impact                             |
| -------- | ---------------------------------- |
| Critical | Severe harm or irreversible loss   |
| Major    | A core requirement fails           |
| Minor    | Limited impact                     |
| Advisory | Preference or optional improvement |

For each target, include all **open verified** findings. `included` means within scope, including an inherited defect the goal requires fixing or the change worsens. `inherited` means unchanged from the original base and outside the fix obligation. `outside` means beyond the agreed goal. Keep closed, disputed, rejected and unverified claims with reasons in triage. An unresolved required check stays pending. A check failure by itself adds no extra deduction.

## Score a round

Save `v1/r1.json`. Replace `BASELINE_ID` with the printed digest. Pin each target's exact base and head. Use a version or content hash for non-code work. Use distinct prefixes for criteria and findings.

```json
{
  "baseline": "BASELINE_ID",
  "round": 1,
  "targets": {
    "export": {
      "base": "version-1",
      "head": "version-2",
      "reviews": { "a": 86, "b": 94 },
      "checks": {
        "C1": {
          "status": "fail",
          "evidence": "export.log line 8, expected 75 and got 50"
        },
        "C2": {
          "status": "pass",
          "evidence": "unit.log line 6, omitted row detected"
        }
      },
      "findings": [
        {
          "id": "F1",
          "scope": "included",
          "severity": "major",
          "evidence": "export.log line 8 and triage.md F1"
        }
      ]
    }
  },
  "failedAttempts": {}
}
```

- Each review value is the reviewer's independent integer score. Omit unavailable reviewers. Include every target even if its evidence is incomplete.
- Checks use `pass`, `fail`, `missing` or `flaky` with a supporting record or reason. An omitted check is missing. Include new regression proofs under the criterion they protect.
- `failedAttempts` counts unsuccessful fixes of still-open blockers, keyed by target then finding or criterion ID. For example, in round three use `{"export":{"F1":2}}` if F1 survived both fixes. Use stable IDs even if a reviewer describes the symptom differently.
- Save a fresh input and result on resume, e.g. `r1-retry.json`. Preserve earlier attempts. Validate the revision on every reused record.

```sh
python3 "$SKILL/score.py" score v1/r1.json > v1/r1.result.json
```

A successful command produces JSON. Read `status` and `action` for the decision. An input error exits nonzero without a score. Fix the indicated record. The example scores 90 and blocks on F1 and C1. Duplicate reports with the same ID deduct once. Conflicting verdicts require adjudication.

Each target starts at 100 and loses points for included defects, down to zero. Critical and major findings, failed required criteria and a missed agreed minimum block acceptance. Missing reviewers or unresolved checks make the score provisional and prevent acceptance even at 100. A stack passes only when every PR passes independently. Never average away a blocker.
