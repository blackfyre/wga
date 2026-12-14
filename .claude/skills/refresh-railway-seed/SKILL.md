---
name: refresh-railway-seed
description: Use when waking the WGA Railway service and refreshing its `wga-volume` seed database from `@wga-src/out/production/wga-src.sqlite`.
---

# Refresh the Railway WGA Seed

Use this skill only for the WGA Railway project associated with this repository.
It copies the authoritative source SQLite database from
`@wga-src/out/production/wga-src.sqlite` to the `wga-volume` persistent volume,
then redeploys the WGA service so its reset data directory is rebuilt from that
seed.

The source database provides records only. Referenced artwork and music assets
must already be available in the configured S3-compatible storage; do not copy
or delete volume assets as part of this workflow.

## Preconditions

- The user has explicitly requested a seed refresh or a Railway wake-up.
- Confirm the source file exists and is a regular SQLite database. Do not create
  an empty replacement if it is missing or invalid.
- The repository is linked to the intended Railway project. Resolve the project,
  environment, and WGA service through `railway status --json`; do not rely on a
  global Railway CLI link from another repository.
- Use `railway volume list --json` with the resolved scope and confirm that
  `wga-volume` is attached to the WGA service.
- Read the WGA service configuration and variable names before mutation. Confirm
  that `WGA_SEED_SQLITE_PATH` is configured for the volume-mounted
  `wga-src.sqlite` path.

## Workflow

1. Calculate a SHA-256 digest and record the size of
   `@wga-src/out/production/wga-src.sqlite`.
2. Inspect the WGA service's volume mount. Convert the configured absolute seed
   path to the volume-relative target path. For example, a `/prod-data` mount and
   `/prod-data/wga-src.sqlite` configuration target `/wga-src.sqlite` in the
   volume API.
3. Upload the source database to that exact volume-relative path:

   ```sh
   railway volume files --volume wga-volume upload \
     "/home/meki/Projects/blackfyre/wga-src/out/production/wga-src.sqlite" \
     "/wga-src.sqlite" \
     --overwrite \
     --project <project-id> --environment <environment-id> --service <service-id>
   ```

   Use the path derived in step 2, not `/wga-src.sqlite` blindly.

4. Download the uploaded file to `/tmp/wga-seed/` and verify its SHA-256 digest
   matches the source exactly. Stop on any mismatch.
5. Redeploy the resolved WGA service using Railway's redeploy operation. This
   wakes a sleeping deployment and causes the reset data directory to bootstrap
   from the refreshed seed.
6. Poll the new deployment until it reaches `SUCCESS`. If it reaches `FAILED`,
   `CRASHED`, `SLEEPING`, or another non-success terminal state, report the
   status and relevant logs; do not claim the refresh succeeded.

## Boundaries

- Never use this skill for a different Railway project, environment, service, or
  volume without explicit user confirmation.
- Never delete, rename, or recreate the volume, database, service, or deployment.
- Never change Railway variables, service configuration, migration files, or
  application code as part of the refresh.
- Preserve unrelated working-tree changes. This workflow updates Railway state;
  it does not modify the WGA repository.
- Do not commit or push unless the user explicitly asks.

## Report

State the resolved project, environment, service, volume mount, source digest,
target path, uploaded-file digest, deployment ID, and final deployment status.
