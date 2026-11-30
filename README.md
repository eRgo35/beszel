# beszel + power (fork)

Personal fork of [henrygd/beszel](https://github.com/henrygd/beszel) that adds a
**Power (W)** chart and a **Power** alert, fed by a Shelly Gen2+ plug the agent
polls over the LAN.

- `power` branch: upstream release tag + one patch commit.
- `ci` branch (default): `.github/workflows/power-sync.yml` runs daily. When upstream
  publishes a release it rebases the patch onto it, runs the tests and publishes
  `ghcr.io/ergo35/beszel:<version>-power` plus a `power-<tag>` release with the
  linux/amd64 agent. If the patch no longer applies or tests fail, it opens an
  issue labelled `power-sync` and publishes nothing.
- Nothing deploys automatically: `deploy/beszel-power-update <tag>`.

Agent settings (`/etc/beszel-agent.env`):

```
SHELLY_URL=http://192.168.0.30
SHELLY_PASSWORD=...
```

Fixing a broken sync: rebase `power` onto the new tag by hand, resolve, push,
then run the workflow (Actions → power-sync → Run workflow).
