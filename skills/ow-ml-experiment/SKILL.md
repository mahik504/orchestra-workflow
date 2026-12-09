---
name: ow-ml-experiment
description: Run or report a model experiment with an honest eval. Use for training, fine-tuning, or a dataset gate. Do not invent accuracy.
---

# ML experiment

| Rule | Detail |
| --- | --- |
| Data | Name the dataset and the split before training |
| Eval | Report the metric the split actually produced |
| Loop | Fixed-budget iterate -> eval -> keep/revert (`autoresearch` pattern) |
| Repeat | Record seed, command, and commit |
| Soup | Use YAML fine-tuning tool only on project scope when requested |

If the number is not in a log, say it was not measured. Record dataset, split, baseline vs delta metric, seed, runtime hardware, and commit hash. Leaderboard numbers you did not reproduce stay out of docs.


## Preconditions

- The task names the files or the acceptance line.

## Procedure

1. The task's paths and acceptance line win.
2. Report the command and the number the run printed.

## Output

The change, the command that checked it, and what that command printed.

## Verify

Say the work is done only after that command has been run.

## Skip

Skip when the human says skip orchestra. Do not add a second conductor.
