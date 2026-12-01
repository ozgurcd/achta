// achta hooks for opencode — generic plugin template shipped with achta.
// Copy to .opencode/plugins/achta.js (one project) or
// ~/.config/opencode/plugins/achta.js (every project). No edits are needed;
// set ACHTA_BIN when achta is not on PATH. Print it with:
//   achta hook print-config --agent opencode
//
// opencode 2 (setup): every tool call goes to `achta hook cd --agent opencode`;
// a non-zero exit blocks the call with achta's reason. After a compaction, and
// on the first request of a session that already has history (a resume), the
// next model request gets `achta hook journal --agent opencode` output as
// system text. opencode 1 (server): the same tool guard.
import { spawnSync } from "node:child_process"
import { Plugin } from "@opencode/plugin"

const ACHTA = process.env.ACHTA_BIN || "achta"

function achta(args, payload, cwd) {
  return spawnSync(ACHTA, ["hook", ...args, "--agent", "opencode"], {
    input: JSON.stringify(payload),
    encoding: "utf8",
    cwd,
    timeout: 10000,
  })
}

// guard runs the location rule; a failure to run achta blocks the call.
function guard(tool, sessionID, args, directory) {
  const run = achta(["cd"], { tool, sessionID: sessionID ?? "", args: args ?? {}, directory }, directory)
  if (run.error) throw new Error(`achta hook cd could not run: ${run.error.message}`)
  if (run.status !== 0) throw new Error((run.stderr || "").trim() || `achta hook cd blocked ${tool}`)
}

// journal returns the context text, or "" on any failure.
function journal(source, sessionID, directory) {
  const run = achta(["journal"], { source, directory, sessionID }, directory)
  return run.status === 0 && !run.error ? (run.stdout || "").trim() : ""
}

export default {
  ...Plugin.define({
    id: "achta.hooks",
    async setup(ctx) {
      const directory = ctx.location.directory
      const pending = new Map()
      const seen = new Set()

      await ctx.tool.hook("execute.before", (event) => {
        guard(event.tool, event.sessionID, event.input, directory)
      })

      await ctx.session.hook("compaction", (event) => {
        pending.set(event.sessionID, "compact")
      })

      await ctx.session.hook("context", (event) => {
        let source = pending.get(event.sessionID)
        if (!seen.has(event.sessionID)) {
          seen.add(event.sessionID)
          if (!source && event.messages.length > 1) source = "resume"
        }
        if (!source) return
        pending.delete(event.sessionID)
        const text = journal(source, event.sessionID, directory)
        if (text) event.system.push({ type: "text", text })
      })
    },
  }),
  async server({ directory }) {
    return {
      "tool.execute.before": async (input, output) => {
        guard(input.tool, input.sessionID, output.args, directory)
      },
    }
  },
}
