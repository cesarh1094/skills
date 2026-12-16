# Comparing revisions

## Before review

Record the original base, the previous reviewed revision and the current revision separately. Freeze the toolchain, inputs, expected behavior and test level for each important protection. Use stable IDs. For each high-risk behavior, choose a small repeatable change that should make a particular check fail. Describe the behavior and expected failure so the experiment survives file moves.

For code, remove a guard or alter a boundary in an isolated copy. For a plan, remove a required dependency and rerun its completeness check. For a diagram, reverse an edge and compare it with the pinned source. Keep each experiment independent. Record why a deliberate change would be unsafe or inapplicable and use another direct check.

## During triage

1. Match reviewer observations to root causes using the failing contract and reproduction, even when titles differ. Keep a stable ID and link every report, old and new. Carry open findings forward until evidence closes them. Record the severity, scope, affected targets, proof, proposed action and failed fix attempts.
2. Reproduce runtime claims against real code with safe fixtures. For non-code work, compare the claim to the pinned source. Record check command, revision, environment, expected and actual result. Reviewers agreeing is supporting evidence.
3. Compare the same check on the relevant revisions. For a previously unknown problem that also fails on the prior revision, save a separate comparison scoring **both** revisions with the new evidence under the same frozen rules. Keep both original scores. Separate points changed by new evidence from points changed by the work.
4. Verify that the previous protections still catch the same defects. First run the unchanged check. Introduce one deliberate defect, verify the expected failure, restore only that change and rerun. A setup failure proves nothing. If a previously caught defect now passes at a required level, record lost coverage even if a different suite still catches it. Distinguish this from a product defect.
5. Repeat inconsistent results under matching conditions. Keep every attempt. A later pass alone leaves the check flaky. Explain the cause and demonstrate a reliable outcome before counting a required check as passed.

| Evidence                                           | Classification   |
| -------------------------------------------------- | ---------------- |
| Passed before, fails now under the same conditions | Regression       |
| Fails both times, first observed now               | Newly discovered |
| Previously recorded and still fails                | Persistent       |
| Previously failed and now passes the same check    | Fixed            |
| Missing or incomparable evidence                   | Unverified       |

Also record whether the original base has the issue. Attribute changes introduced by a moving base separately. If a comparison is impossible, explain the gap and leave progress unknown for that item. Keep exploratory checks separate from required evidence.

## After fixes

Keep a focused project test for each confirmed behavioral fix when practical. Otherwise save a repeatable check with the loop. Before dropping or rewriting tests, show that each distinct protection still works at the required level. Record failures against the original behavior and passing results after the fix. Reuse the same checks in later rounds.

For each round, retain the original inputs, reviewer reports, triage, comparison results, evidence and diff. In the summary, show what changed, what was learned about older revisions, which findings were rejected and why, what remains unverified, and the point change for each ID.
